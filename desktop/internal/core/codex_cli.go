package core

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// The only executable accepted by this adapter is the installed official CLI.
// This does not certify its sandbox. No project directory, credentials from
// Nyra, arbitrary arguments, or model-supplied commands are passed to it.
func codexPath() (string, error) {
	name := "codex"
	if runtime.GOOS == "windows" {
		name = "codex.exe"
	}
	p, e := exec.LookPath(name)
	if e != nil || !filepath.IsAbs(p) {
		return "", errors.New("Codex CLI executable not found on PATH; install the official standalone CLI")
	}
	return p, nil
}
func codexEnv() []string {
	var env []string
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		// Do not inherit provider tokens or unrelated app credentials. Preserve only
		// OS/runtime paths and the official CLI's existing auth-home location.
		switch strings.ToUpper(key) {
		case "SYSTEMROOT", "WINDIR", "SYSTEMDRIVE", "COMSPEC", "PATH", "PATHEXT", "HOME", "USERPROFILE", "HOMEDRIVE", "HOMEPATH", "APPDATA", "LOCALAPPDATA", "PROGRAMDATA", "PROGRAMFILES", "PROGRAMFILES(X86)", "TEMP", "TMP", "TMPDIR", "USERNAME", "USER", "LOGNAME", "USERDOMAIN", "CODEX_HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_RUNTIME_DIR", "SSL_CERT_FILE", "SSL_CERT_DIR", "LANG", "LC_ALL":
			env = append(env, v)
		}
	}
	return env
}

type limitedText struct {
	b   strings.Builder
	max int
}

func (w *limitedText) Write(p []byte) (int, error) {
	n := w.max - w.b.Len()
	if n > len(p) {
		n = len(p)
	}
	if n > 0 {
		w.b.Write(p[:n])
	}
	return len(p), nil
}

// Keep login checks separate from paid model calls. Only an explicit positive
// ChatGPT status is cacheable; never accept an API-key login or an unknown result.
const codexAuthTTL = 5 * time.Minute
const codexAuthProbeTimeout = 12 * time.Second

type codexAuthError struct {
	kind string
	exit int
}

func (e *codexAuthError) Error() string {
	switch e.kind {
	case "authentication":
		return "Codex CLI is not logged in with ChatGPT; run codex login status and select ChatGPT login if needed"
	case "cli_auth_timeout":
		return "Codex login status timed out; this does not mean you are logged out. Retry the provider check or resume the task"
	case "cli_auth_process":
		return fmt.Sprintf("Codex login status process failed (exit=%d); check the CLI in your terminal", e.exit)
	default:
		return "Codex login status returned an unrecognized result; check the CLI version and login status in your terminal"
	}
}

func interpretCodexLogin(ctxErr, processErr error, code int, output string) error {
	if errors.Is(ctxErr, context.Canceled) {
		return context.Canceled
	}
	if errors.Is(ctxErr, context.DeadlineExceeded) {
		return &codexAuthError{"cli_auth_timeout", code}
	}
	positive, negative := false, false
	for _, line := range strings.Split(strings.ToLower(output), "\n") {
		line = strings.TrimSpace(line)
		positive = positive || line == "logged in using chatgpt"
		negative = negative || line == "not logged in" || strings.HasPrefix(line, "logged in using an api key") || strings.HasPrefix(line, "logged in using api key")
	}
	if negative {
		return &codexAuthError{"authentication", code}
	}
	if processErr != nil || code != 0 {
		return &codexAuthError{"cli_auth_process", code}
	}
	if !positive {
		return &codexAuthError{"cli_auth_unknown", code}
	}
	return nil
}

func codexLogin(ctx context.Context, path, dir string, env []string) error {
	cmd := backgroundCommand(ctx, path, "login", "status")
	cmd.Dir = dir
	cmd.Env = env
	cmd.WaitDelay = time.Second
	out := &limitedText{max: 8192}
	cmd.Stdout = out
	cmd.Stderr = out
	err := cmd.Run()
	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	return interpretCodexLogin(ctx.Err(), err, code, out.b.String())
}

type codexAuthCache struct {
	gate    chan struct{}
	mu      sync.Mutex
	key     string
	until   time.Time
	probe   func(context.Context, string, string, []string) error
	timeout time.Duration
}

func newCodexAuthCache(probe func(context.Context, string, string, []string) error, timeout time.Duration) *codexAuthCache {
	return &codexAuthCache{gate: make(chan struct{}, 1), probe: probe, timeout: timeout}
}

var codexAuth = newCodexAuthCache(codexLogin, codexAuthProbeTimeout)

func codexAuthKey(path string, env []string) string {
	// In-memory only; not logged or persisted. Include the CLI/auth environment.
	return path + "\x00" + strings.Join(env, "\x00")
}
func (a *codexAuthCache) invalidate(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.key == key {
		a.key, a.until = "", time.Time{}
	}
}
func (a *codexAuthCache) confirm(ctx context.Context, path, dir string, env []string, force bool) error {
	key := codexAuthKey(path, env)
	// Serialize checks, not inference. Waiting is cancellable.
	select {
	case a.gate <- struct{}{}:
		defer func() { <-a.gate }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	a.mu.Lock()
	cached := !force && a.key == key && time.Now().Before(a.until)
	if force && a.key == key {
		a.key, a.until = "", time.Time{}
	}
	a.mu.Unlock()
	if cached {
		trace(ctx, "cli.auth", "result=cached_chatgpt")
		return nil
	}
	var err error
	for attempt := 1; attempt <= 2; attempt++ {
		start := time.Now()
		probeCtx, cancel := context.WithTimeout(ctx, a.timeout)
		err = a.probe(probeCtx, path, dir, env)
		cancel()
		kind, exit := failureClass(err), -1
		if err == nil {
			kind, exit = "confirmed_chatgpt", 0
		}
		var status *codexAuthError
		if errors.As(err, &status) {
			exit = status.exit
		}
		trace(ctx, "cli.auth", fmt.Sprintf("attempt=%d result=%s exit=%d elapsed_ms=%d", attempt, kind, exit, time.Since(start).Milliseconds()))
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			a.mu.Lock()
			a.key, a.until = key, time.Now().Add(codexAuthTTL)
			a.mu.Unlock()
			return nil
		}
		a.invalidate(key)
		// Retry only transient status failures, never model generation or
		// confirmed non-ChatGPT login. Unknown output needs operator inspection.
		if kind != "cli_auth_timeout" && kind != "cli_auth_process" {
			break
		}
		if attempt == 1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(250 * time.Millisecond):
			}
		}
	}
	return err
}
func checkCodex(ctx context.Context) (ProviderCheck, error) {
	start := time.Now()
	path, e := codexPath()
	if e != nil {
		return ProviderCheck{}, e
	}
	dir, e := os.MkdirTemp("", "nyra-codex-check-")
	if e != nil {
		return ProviderCheck{}, errors.New("could not prepare CLI check")
	}
	defer os.RemoveAll(dir)
	// The peer RPC has a longer deadline for explicit provider discovery.
	ctx, cancel := context.WithTimeout(ctx, 28*time.Second)
	defer cancel()
	if e = codexAuth.confirm(ctx, path, dir, codexEnv(), true); e != nil {
		return ProviderCheck{}, e
	}
	return ProviderCheck{Models: []string{"default"}, DurationMS: time.Since(start).Milliseconds()}, nil
}
func codexCompletion(ctx context.Context, model, prompt string, progress func(string), redact func(string) string) (string, error) {
	path, e := codexPath()
	if e != nil {
		return "", e
	}
	dir, e := os.MkdirTemp("", "nyra-codex-")
	if e != nil {
		return "", errors.New("could not prepare CLI workspace")
	}
	defer os.RemoveAll(dir)
	env := codexEnv()
	key := codexAuthKey(path, env)
	e = codexAuth.confirm(ctx, path, dir, env, false)
	if e != nil {
		return "", e
	}
	args := []string{"exec", "--ignore-user-config", "--ephemeral", "--json", "--sandbox", "read-only", "--skip-git-repo-check", "-c", `approval_policy="never"`}
	if model != "default" {
		args = append(args, "--model="+model)
	}
	args = append(args, "-")
	callCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := backgroundCommand(callCtx, path, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdin = strings.NewReader(codexBrokerPrompt(prompt))
	stderr := &limitedText{max: 32 * 1024}
	cmd.Stderr = stderr
	cmd.WaitDelay = 2 * time.Second
	stdout, e := cmd.StdoutPipe()
	if e != nil {
		return "", errors.New("could not open Codex event pipe")
	}
	if e = cmd.Start(); e != nil {
		codexAuth.invalidate(key)
		return "", errors.New("could not start Codex CLI")
	}
	trace(ctx, "cli", "Codex process started; read-only requested; no API key supplied")
	closed := make(chan struct{})
	defer close(closed)
	go func() {
		select {
		case <-callCtx.Done():
			stdout.Close()
		case <-closed:
		}
	}()
	answer, parseErr := readCodexEvents(ctx, stdout, progress, redact)
	if parseErr != nil && providerFailureKind(parseErr) != "cli_incomplete" {
		cancel()
	}
	waitErr := cmd.Wait()
	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	trace(ctx, "cli", fmt.Sprintf("process exit=%d", code))
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err := codexExitFailure(code, parseErr, waitErr, stderr.b.String()); err != nil {
		kind := providerFailureKind(err)
		if kind != "provider_quota" && kind != "provider_rate_limit" && kind != "cli_interrupted" {
			codexAuth.invalidate(key)
		}
		trace(ctx, "cli.failure", "class="+failureClass(err))
		return "", err
	}
	return answer, nil
}

// Native CLI actions remain disabled; Nyra's broker executes all explicitly
// offered tools, including candidate writes and delegation, on the next turn.
func codexBrokerPrompt(prompt string) string {
	return "You are a Nyra development agent. Use ALL NYRA_TOOL capabilities offered in the task below, including creating/editing candidate files, delegation, peer messages and verification when offered. To execute Nyra tools, output one NYRA_TOOL request or one NYRA_TOOLS JSON array of independent operations as your entire final message. Nyra executes them and returns actual results in the next request. Prefer batching independent operations; avoid polling state already supplied. You are NOT restricted to read-only Nyra tools. Do not invoke native Codex tools or attempt to access the temporary CLI environment; its sandbox is separate from the Nyra workspace. Follow the actual task and use available broker tools to implement, not just propose.\n" + prompt
}
func readCodexEvents(ctx context.Context, r io.Reader, progress func(string), redact func(string) string) (string, error) {
	lr := &io.LimitedReader{R: r, N: 2*1024*1024 + 1}
	sc := bufio.NewScanner(lr)
	sc.Buffer(make([]byte, 4096), 256*1024)
	answer := ""
	done := false
	for sc.Scan() {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		var e struct {
			Type    string          `json:"type"`
			Message string          `json:"message"`
			Error   json.RawMessage `json:"error"`
			Item    struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"item"`
			Usage *struct {
				Input  int `json:"input_tokens"`
				Output int `json:"output_tokens"`
				Cached int `json:"cached_input_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			return "", errors.New("unexpected Codex JSON event")
		}
		switch e.Type {
		case "error", "turn.failed":
			if failure := classifiedProviderError(e.Message + " " + string(e.Error)); failure != nil {
				return "", failure
			}
			return "", &providerFailure{"cli_failed_turn", "Codex reported a failed turn; check CLI authentication, usage and sandbox"}
		case "item.started", "item.completed":
			switch e.Item.Type {
			case "agent_message":
				if e.Type == "item.completed" {
					recordFirstDelta(ctx)
					answer = e.Item.Text
					if len(answer) > 32768 {
						return "", errors.New("Codex output exceeds display limit")
					}
					if progress != nil {
						progress(redact(answer))
					}
				}
			case "reasoning", "todo_list", "plan": // Only status metadata, no raw reasoning output.
			default:
				return "", errors.New("Codex attempted a tool action or emitted an unknown item outside Nyra broker mode; run stopped")
			}
		case "turn.completed":
			done = true
			if e.Usage != nil {
				recordUsage(ctx, &completionUsage{Prompt: e.Usage.Input, Completion: e.Usage.Output, Total: e.Usage.Input + e.Usage.Output})
				trace(ctx, "cli", fmt.Sprintf("input_tokens=%d output_tokens=%d cached_input_tokens=%d", e.Usage.Input, e.Usage.Output, e.Usage.Cached))
			} else {
				trace(ctx, "cli", "usage=unavailable")
			}
		}
	}
	if sc.Err() != nil || lr.N <= 0 {
		return "", &providerFailure{"cli_stream_invalid", "Codex stream exceeded its buffer or could not be read"}
	}
	if !done || strings.TrimSpace(answer) == "" {
		return "", &providerFailure{"cli_incomplete", "Codex stream ended without a complete final answer"}
	}
	return redact(answer), nil
}
