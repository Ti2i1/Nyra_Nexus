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
func codexLogin(ctx context.Context, path, dir string) error {
	cmd := exec.CommandContext(ctx, path, "login", "status")
	cmd.Dir = dir
	cmd.Env = codexEnv()
	cmd.WaitDelay = time.Second
	out := &limitedText{max: 8192}
	cmd.Stdout = out
	cmd.Stderr = out
	if cmd.Run() != nil || !strings.Contains(strings.ToLower(out.b.String()), "logged in using chatgpt") {
		return errors.New("Codex ChatGPT login not confirmed; run codex login status and sign in with ChatGPT in the terminal")
	}
	return nil
}
func checkCodex() (ProviderCheck, error) {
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
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if e = codexLogin(ctx, path, dir); e != nil {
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
	authCtx, cancelAuth := context.WithTimeout(ctx, 4*time.Second)
	e = codexLogin(authCtx, path, dir)
	cancelAuth()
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
	cmd := exec.CommandContext(callCtx, path, args...)
	cmd.Dir = dir
	cmd.Env = codexEnv()
	cmd.Stdin = strings.NewReader(codexBrokerPrompt(prompt))
	cmd.Stderr = io.Discard
	cmd.WaitDelay = 2 * time.Second
	stdout, e := cmd.StdoutPipe()
	if e != nil {
		return "", errors.New("could not open Codex event pipe")
	}
	if e = cmd.Start(); e != nil {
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
	if parseErr != nil {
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
	if parseErr != nil {
		return "", parseErr
	}
	if waitErr != nil {
		return "", errors.New("Codex exited unsuccessfully; check terminal login, sandbox and usage limits")
	}
	return answer, nil
}

// Native CLI actions remain disabled; Nyra's broker executes all explicitly
// offered tools, including candidate writes and delegation, on the next turn.
func codexBrokerPrompt(prompt string) string {
	return "You are a Nyra development agent. Use ALL NYRA_TOOL capabilities offered in the task below, including creating/editing candidate files, delegation, peer messages and verification when offered. To execute a Nyra tool, output its NYRA_TOOL request as your entire final message. Nyra executes it and returns its real result in the next request. You are NOT restricted to read-only Nyra tools. Do not invoke native Codex tools or attempt to access the temporary CLI environment; its sandbox is separate from the Nyra workspace. Follow the actual task and use available broker tools to implement, not just propose.\n" + prompt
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
			Type string `json:"type"`
			Item struct {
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
			return "", errors.New("Codex reported a failed turn; check CLI authentication, usage and sandbox")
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
	if sc.Err() != nil || lr.N <= 0 || !done || strings.TrimSpace(answer) == "" {
		return "", errors.New("Codex stream ended without a complete final answer")
	}
	return redact(answer), nil
}
