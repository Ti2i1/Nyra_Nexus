package core

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProjectGitInitAndRoot(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new project with spaces")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	// Registry subprocesses must not inherit repository redirection from Git.
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "wrong.git"))
	if _, err := runProjectGit(dir, "-c", "init.templateDir=", "init", "--quiet", dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		t.Fatal(err)
	}
	root, err := repositoryRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	a, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(a, b) {
		t.Fatalf("wrong root: %s", root)
	}
}

func TestProjectGitErrorDiagnostics(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	err := projectGitError(ctx, "git init", errors.New("killed"))
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "30s") {
		t.Fatal(err)
	}
	err = projectGitError(context.Background(), "git init", exec.ErrNotFound)
	if !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), "PATH") {
		t.Fatal(err)
	}
	// An invalid Git operation is a real process exit, not an auth or timeout error.
	_, err = runProjectGit(t.TempDir(), "rev-parse", "--invalid-option-for-nyra-fixture", "--show-toplevel")
	if err == nil || !strings.Contains(err.Error(), "exit ") {
		t.Fatalf("missing Git exit diagnostic: %v", err)
	}
}
