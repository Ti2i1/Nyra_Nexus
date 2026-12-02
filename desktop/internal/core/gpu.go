package core

import (
	"context"
	"encoding/csv"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type GPUCounter struct {
	Index    int     `json:"index"`
	Name     string  `json:"name"`
	Util     float64 `json:"util"`
	UsedMiB  uint64  `json:"usedMiB"`
	TotalMiB uint64  `json:"totalMiB"`
}

func parseGPUCounters(raw string) ([]GPUCounter, error) {
	if len(raw) > 16384 {
		return nil, errors.New("GPU response too large")
	}
	r := csv.NewReader(strings.NewReader(raw))
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = 5
	records, err := r.ReadAll()
	if err != nil || len(records) > 16 {
		return nil, errors.New("invalid GPU response")
	}
	out := []GPUCounter{}
	for _, record := range records {
		index, e1 := strconv.Atoi(strings.TrimSpace(record[0]))
		util, e2 := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
		used, e3 := strconv.ParseUint(strings.TrimSpace(record[3]), 10, 64)
		total, e4 := strconv.ParseUint(strings.TrimSpace(record[4]), 10, 64)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || index < 0 || !(util >= 0 && util <= 100) || total == 0 || used > total {
			continue
		}
		out = append(out, GPUCounter{index, clipped(plainOutput(record[1]), 100), util, used, total})
	}
	if len(out) == 0 {
		return nil, errors.New("no readable NVIDIA GPU counters")
	}
	return out, nil
}
func sampleGPU() ([]GPUCounter, error) {
	path := nvidiaSMIPath()
	if path == "" {
		return nil, errors.New("NVIDIA driver telemetry unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--query-gpu=index,name,utilization.gpu,memory.used,memory.total", "--format=csv,noheader,nounits")
	hideTelemetryConsole(cmd)
	raw, err := cmd.Output()
	if err != nil {
		return nil, errors.New("NVIDIA driver telemetry unavailable")
	}
	return parseGPUCounters(string(raw))
}
