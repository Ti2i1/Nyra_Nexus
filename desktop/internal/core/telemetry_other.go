//go:build !windows && !linux

package core

import "os/exec"

func readHostCounters() (uint64, uint64, uint64, uint64) { return 0, 0, 0, 0 }
func nvidiaSMIPath() string                              { return "" }
func hideTelemetryConsole(c *exec.Cmd)                   {}
