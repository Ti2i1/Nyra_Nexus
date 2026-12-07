package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCodexLoginStatusInterpretation(t *testing.T) {
	for _, tc := range []struct {
		name, text, want   string
		code               int
		ctxErr, processErr error
	}{
		{"user Windows 0.173.0", "Logged in using ChatGPT\r\n", "none", 0, nil, nil},
		{"case whitespace", "  logged in using ChatGPT  \n", "none", 0, nil, nil},
		{"timeout", "", "cli_auth_timeout", -1, context.DeadlineExceeded, errors.New("killed")},
		{"cancel", "", "cancelled", -1, context.Canceled, errors.New("killed")},
		{"exit", "secret not for logs", "cli_auth_process", 2, nil, errors.New("exit")},
		{"not logged in", "Not logged in\n", "authentication", 1, nil, errors.New("exit")},
		{"API key", "Logged in using an API key: sensitive\n", "authentication", 0, nil, nil},
		{"ambiguous", "Logged in using ChatGPT\nNot logged in\n", "authentication", 0, nil, nil},
		{"unknown status", "authenticated somehow", "cli_auth_unknown", 0, nil, nil},
		{"not a success line", "Error: expected Logged in using ChatGPT", "cli_auth_unknown", 0, nil, nil},
		{"positive with exit", "Logged in using ChatGPT", "cli_auth_process", 1, nil, errors.New("exit")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := interpretCodexLogin(tc.ctxErr, tc.processErr, tc.code, tc.text)
			if got := failureClass(err); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
			if err != nil && (strings.Contains(err.Error(), "sensitive") || strings.Contains(err.Error(), "secret not for logs")) {
				t.Fatal("raw login output leaked")
			}
		})
	}
}

func TestCodexAuthCacheContinuationAndRetry(t *testing.T) {
	var n int
	var events []string
	ctx := context.WithValue(context.Background(), traceKey{}, func(k, d string) { events = append(events, k+" "+d) })
	cache := newCodexAuthCache(func(ctx context.Context, _, _ string, _ []string) error {
		n++
		if n == 1 {
			<-ctx.Done()
			return &codexAuthError{"cli_auth_timeout", -1}
		}
		return nil
	}, 5*time.Millisecond)
	env := []string{"CODEX_HOME=fixture"}
	// One preflight transient failure; subsequent seven model continuations
	// reuse a confirmed login rather than invoking another fragile process.
	for i := 0; i < 7; i++ {
		if e := cache.confirm(ctx, "codex.exe", "unused", env, false); e != nil {
			t.Fatal(e)
		}
	}
	if n != 2 {
		t.Fatalf("expected two status probes for seven continuations, got %d", n)
	}
	joined := strings.Join(events, "\n")
	if !strings.Contains(joined, "result=cli_auth_timeout") || strings.Count(joined, "result=cached_chatgpt") != 6 || strings.Contains(joined, "CODEX_HOME") {
		t.Fatal(joined)
	}
	if err := cache.confirm(ctx, "codex.exe", "unused", env, true); err != nil || n != 3 {
		t.Fatalf("forced discovery: %d %v", n, err)
	}
	cache.mu.Lock()
	cache.until = time.Now().Add(-time.Second)
	cache.mu.Unlock()
	if err := cache.confirm(ctx, "codex.exe", "unused", env, false); err != nil || n != 4 {
		t.Fatalf("expiry: %d %v", n, err)
	}
	if err := cache.confirm(ctx, "codex.exe", "unused", []string{"CODEX_HOME=other"}, false); err != nil || n != 5 {
		t.Fatalf("changed environment: %d %v", n, err)
	}
	cache.invalidate(codexAuthKey("codex.exe", []string{"CODEX_HOME=other"}))
	if err := cache.confirm(ctx, "codex.exe", "unused", []string{"CODEX_HOME=other"}, false); err != nil || n != 6 {
		t.Fatalf("invalidated: %d %v", n, err)
	}
}

func TestCodexAuthDoesNotCacheNegativeOrUnknownStatus(t *testing.T) {
	for _, kind := range []string{"authentication", "cli_auth_unknown"} {
		t.Run(kind, func(t *testing.T) {
			n := 0
			c := newCodexAuthCache(func(context.Context, string, string, []string) error {
				n++
				if n == 1 {
					return nil
				}
				return &codexAuthError{kind, 1}
			}, time.Second)
			if err := c.confirm(context.Background(), "codex", "unused", nil, false); err != nil {
				t.Fatal(err)
			}
			if err := c.confirm(context.Background(), "codex", "unused", nil, true); failureClass(err) != kind {
				t.Fatal(err)
			}
			if err := c.confirm(context.Background(), "codex", "unused", nil, false); failureClass(err) != kind || n != 3 {
				t.Fatalf("stale success or unexpected retry: n=%d err=%v", n, err)
			}
		})
	}
}

func TestCodexAuthConcurrentAndCancellation(t *testing.T) {
	var n atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	c := newCodexAuthCache(func(ctx context.Context, _, _ string, _ []string) error {
		if n.Add(1) == 1 {
			close(started)
		}
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}, 3*time.Second)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := c.confirm(context.Background(), "codex", "unused", nil, false); e != nil {
				t.Error(e)
			}
		}()
	}
	<-started
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := c.confirm(ctx, "codex", "unused", nil, false); !errors.Is(e, context.Canceled) {
		t.Fatalf("waiting check ignored cancellation: %v", e)
	}
	close(release)
	wg.Wait()
	if n.Load() != 1 {
		t.Fatalf("parallel probes were not coalesced: %d", n.Load())
	}
}

func TestCodexLoginSubprocessFixture(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX executable fixture; parser and cache tests also run on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "fake-codex")
	for _, tc := range []struct {
		script, want string
		timeout      time.Duration
	}{
		{"printf 'Logged in using ChatGPT\\n' >&2", "none", time.Second},
		{"printf 'Not logged in\\n'; exit 1", "authentication", time.Second},
		{"printf 'private diagnostic\\n' >&2; exit 7", "cli_auth_process", time.Second},
		{"exec sleep 2", "cli_auth_timeout", 20 * time.Millisecond},
	} {
		if e := os.WriteFile(path, []byte("#!/bin/sh\n"+tc.script+"\n"), 0700); e != nil {
			t.Fatal(e)
		}
		ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
		err := codexLogin(ctx, path, dir, []string{"PATH=/usr/bin:/bin"})
		cancel()
		if failureClass(err) != tc.want {
			t.Fatalf("want %s, got %s: %v", tc.want, failureClass(err), err)
		}
		if err != nil && strings.Contains(err.Error(), "private diagnostic") {
			t.Fatal("leaked process output")
		}
	}
}

// Run the actual adapter, with an executable fixture instead of a real model.
// A second login-status process would fail: the seven continuation calls must
// use the positive cache, not abandon the assignment between tool calls.
func TestCodexAuthAcrossActualAdapterContinuations(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX executable fixture; cache tests also run on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "codex")
	script := `#!/bin/sh
case "$1" in
login)
  if [ -e "$CODEX_HOME/probed" ]; then exit 7; fi
  : > "$CODEX_HOME/probed"
  printf 'Logged in using ChatGPT\n'
  ;;
exec)
  cat >/dev/null
  printf '%s\n' '{"type":"item.completed","item":{"type":"agent_message","text":"fixture result"}}' '{"type":"turn.completed","usage":{"input_tokens":5,"output_tokens":2}}'
  ;;
*) exit 9 ;;
esac
`
	if e := os.WriteFile(path, []byte(script), 0700); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CODEX_HOME", dir)
	key := codexAuthKey(path, codexEnv())
	t.Cleanup(func() { codexAuth.invalidate(key) })
	var events []string
	ctx := context.WithValue(context.Background(), traceKey{}, func(k, d string) { events = append(events, k+" "+d) })
	for i := 0; i < 7; i++ {
		text, e := codexCompletion(ctx, "default", "fixture task", nil, func(v string) string { return v })
		if e != nil || text != "fixture result" {
			t.Fatalf("continuation %d: %q %v", i, text, e)
		}
	}
	traceText := strings.Join(events, "\n")
	if strings.Count(traceText, "result=confirmed_chatgpt") != 1 || strings.Count(traceText, "result=cached_chatgpt") != 6 {
		t.Fatal(traceText)
	}
}
