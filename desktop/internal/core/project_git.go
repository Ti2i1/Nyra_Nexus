package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode"
)

// Local Git startup can take several seconds on Windows, particularly during
// a cold build. This deadline applies only to explicit project registry actions.
const projectGitTimeout = 30 * time.Second

// Callers supply fixed Git operations, never agent-provided commands.
func runProjectGit(dir string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), projectGitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.WaitDelay = 2 * time.Second
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(entry), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0")
	output, err := cmd.Output()
	if err == nil {
		return output, nil
	}
	operation := "git rev-parse"
	if len(args) > 0 && args[0] == "-c" {
		operation = "git init"
	}
	return nil, projectGitError(ctx, operation, err)
}

func projectGitError(ctx context.Context, operation string, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%s timed out after %s: %w", operation, projectGitTimeout, context.DeadlineExceeded)
	}
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("%s: install Git and make it available on PATH: %w", operation, err)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		// Output captures a bounded prefix/suffix of stderr; keep the local UI
		// diagnostic compact and strip terminal control characters.
		detail := strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, string(exit.Stderr)))
		runes := []rune(detail)
		if len(runes) > 512 {
			detail = string(runes[:512]) + "..."
		}
		if detail != "" {
			return fmt.Errorf("%s failed (exit %d): %s", operation, exit.ExitCode(), detail)
		}
		return fmt.Errorf("%s failed (exit %d)", operation, exit.ExitCode())
	}
	return fmt.Errorf("%s could not complete: %w", operation, err)
}
