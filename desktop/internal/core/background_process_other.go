//go:build !windows

package core

import "os/exec"

func hideBackgroundConsole(*exec.Cmd) {}
