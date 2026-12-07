//go:build !windows

package peer

import "os/exec"

func hideConsole(*exec.Cmd) {}
