package core

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000 // Windows CREATE_NO_WINDOW

func hideBackgroundConsole(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= createNoWindow
}
