package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestBackgroundProcessFixture(t *testing.T) {
	if os.Getenv("NYRA_BACKGROUND_TEST") != "1" {
		return
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		os.Exit(3)
	}
	fmt.Fprint(os.Stdout, "stdout:"+string(input))
	fmt.Fprint(os.Stderr, "stderr:fixture")
	os.Exit(7)
}

func TestBackgroundProcessPipesAndExit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := backgroundCommand(ctx, os.Args[0], "-test.run=^TestBackgroundProcessFixture$")
	cmd.Env = append(os.Environ(), "NYRA_BACKGROUND_TEST=1")
	cmd.Stdin = strings.NewReader("tool request")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("exit: %v", err)
	}
	if string(out) != "stdout:tool request" || stderr.String() != "stderr:fixture" {
		t.Fatalf("pipes: %q / %q", out, stderr.String())
	}
}

func TestBackgroundProcessCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cmd := backgroundCommand(ctx, os.Args[0], "-test.run=^TestBackgroundProcessFixture$")
	if err := cmd.Run(); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}
