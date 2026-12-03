//go:build !windows && !linux

package core

func readHostCounters() (uint64, uint64, uint64, uint64) { return 0, 0, 0, 0 }
func nvidiaSMIPath() string                              { return "" }
