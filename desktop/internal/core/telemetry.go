package core

import (
	"runtime"
	"sync"
	"time"
)

type SystemSample struct {
	GPUs     []GPUCounter `json:"gpus"`
	GPUAt    string       `json:"gpuAt"`
	At       string       `json:"at"`
	CPU      *float64     `json:"cpu"`
	RAMUsed  uint64       `json:"ramUsed"`
	RAMTotal uint64       `json:"ramTotal"`
	CoreHeap uint64       `json:"coreHeap"`
}
type systemMeter struct {
	gpus                        []GPUCounter
	gpuAt                       string
	gpuPending                  bool
	gpuNext                     time.Time
	mu                          sync.Mutex
	previousTotal, previousIdle uint64
}

func (m *systemMeter) sample() SystemSample {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if !m.gpuPending && now.After(m.gpuNext) {
		m.gpuPending = true
		go func() {
			gpus, err := sampleGPU()
			m.mu.Lock()
			defer m.mu.Unlock()
			m.gpuPending = false
			m.gpus = gpus
			m.gpuAt = time.Now().UTC().Format(time.RFC3339Nano)
			interval := 5 * time.Second
			if err != nil {
				interval = 30 * time.Second
			}
			m.gpuNext = time.Now().Add(interval)
		}()
	}
	v := SystemSample{GPUs: append([]GPUCounter(nil), m.gpus...), GPUAt: m.gpuAt, At: time.Now().UTC().Format(time.RFC3339Nano)}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	v.CoreHeap = mem.HeapAlloc
	total, idle, used, capacity := readHostCounters()
	v.RAMUsed = used
	v.RAMTotal = capacity
	if m.previousTotal > 0 && total > m.previousTotal && idle >= m.previousIdle {
		d := total - m.previousTotal
		i := idle - m.previousIdle
		if i <= d {
			value := 100 * float64(d-i) / float64(d)
			v.CPU = &value
		}
	}
	m.previousTotal = total
	m.previousIdle = idle
	return v
}
