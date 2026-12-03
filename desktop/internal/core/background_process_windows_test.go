package core

import (
	"context"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

func TestBackgroundProcessWindowsFlags(t *testing.T) {
	cmd := backgroundCommand(context.Background(), "fixture.exe")
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow || cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatal("background console suppression missing")
	}
	// Preserve unrelated process attributes instead of replacing them.
	const normalPriorityClass = 0x20
	original := &syscall.SysProcAttr{CreationFlags: normalPriorityClass}
	existing := &exec.Cmd{SysProcAttr: original}
	hideBackgroundConsole(existing)
	if existing.SysProcAttr != original || !original.HideWindow || original.CreationFlags != normalPriorityClass|createNoWindow {
		t.Fatal("existing process attributes lost")
	}
}

// Executed during the native Windows build tests, not during cross-compilation.
func TestBackgroundProcessConsoleFixture(t *testing.T) {
	if os.Getenv("NYRA_BACKGROUND_CONSOLE_TEST") != "1" {
		return
	}
	window, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleWindow").Call()
	if window != 0 {
		os.Exit(9)
	}
	os.Exit(0)
}

func TestBackgroundProcessNoConsole(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := backgroundCommand(ctx, os.Args[0], "-test.run=^TestBackgroundProcessConsoleFixture$")
	cmd.Env = append(os.Environ(), "NYRA_BACKGROUND_CONSOLE_TEST=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("background child console check: %v (%s)", err, out)
	}
}
