package core

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func readHostCounters() (total, idle, used, capacity uint64) {
	if raw, e := os.ReadFile("/proc/stat"); e == nil {
		line, _, _ := strings.Cut(string(raw), "\n")
		fields := strings.Fields(line)
		if len(fields) >= 5 && fields[0] == "cpu" {
			for j, f := range fields[1:] {
				if j >= 8 {
					break
				}
				n, _ := strconv.ParseUint(f, 10, 64)
				total += n
				if j == 3 || j == 4 {
					idle += n
				}
			}
		}
	}
	if raw, e := os.ReadFile("/proc/meminfo"); e == nil {
		var avail uint64
		for _, line := range strings.Split(string(raw), "\n") {
			f := strings.Fields(line)
			if len(f) < 2 {
				continue
			}
			n, _ := strconv.ParseUint(f[1], 10, 64)
			if f[0] == "MemTotal:" {
				capacity = n * 1024
			}
			if f[0] == "MemAvailable:" {
				avail = n * 1024
			}
		}
		if avail > 0 && capacity >= avail {
			used = capacity - avail
		} else {
			capacity = 0
		}
	}
	return
}
func nvidiaSMIPath() string {
	const path = "/usr/bin/nvidia-smi"
	if info, e := os.Stat(path); e == nil && info.Mode().IsRegular() {
		return path
	}
	return ""
}
func hideTelemetryConsole(c *exec.Cmd) {}
