package core

import (
	"context"
	"os/exec"
)

// backgroundCommand is for non-interactive desktop/core subprocesses only.
// Keep the normal stdin/stdout/stderr pipes and cancellation behaviour while
// preventing a Windows console window from interrupting the operator.
func backgroundCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	hideBackgroundConsole(cmd)
	return cmd
}
