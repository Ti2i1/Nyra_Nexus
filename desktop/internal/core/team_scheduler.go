package core

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

func schedulingLimits(s TeamSpec) (parallel, local int) {
	parallel, local = s.Parallelism, s.LocalSlots
	if parallel < 1 {
		parallel = 1
	}
	if local < 1 {
		local = 1
	}
	if local > parallel {
		local = parallel
	}
	return
}

// All loopback servers share one hardware lane by default, even if they use
// different ports or profiles. Remote providers are independent by endpoint;
// the official Codex CLI has a single lane. Operator can opt in to more local
// slots only after configuring the inference server for concurrent sequences.
func inferenceLane(endpoint string) string {
	if strings.HasPrefix(endpoint, "http://") {
		return "local"
	}
	return strings.TrimSuffix(endpoint, "/")
}
func allWorkers(n int) []int {
	out := make([]int, 0, n-1)
	for i := 1; i < n; i++ {
		out = append(out, i)
	}
	return out
}
func hasWorker(workers []int, id int) bool {
	for _, i := range workers {
		if i == id {
			return true
		}
	}
	return false
}

// Deliberately tiny protocol: only existing worker IDs are accepted; no model
// can change the approved provider list, spawn shell processes or set budgets.
func parseWorkerSelection(text string, n int) (workers []int, body string, valid bool) {
	line, body, found := strings.Cut(strings.TrimSpace(text), "\n")
	if !found || !strings.HasPrefix(strings.ToUpper(line), "WORKERS:") || strings.TrimSpace(body) == "" {
		return nil, "", false
	}
	selection := strings.TrimSpace(line[len("WORKERS:"):])
	if strings.EqualFold(selection, "none") {
		return []int{}, strings.TrimSpace(body), true
	}
	for _, item := range strings.Split(selection, ",") {
		i, e := strconv.Atoi(strings.TrimSpace(item))
		if e != nil || i < 1 || i >= n || hasWorker(workers, i) {
			return nil, "", false
		}
		workers = append(workers, i)
	}
	return workers, strings.TrimSpace(body), true
}

type workerResult struct {
	text string
	err  error
}
type waveResults struct {
	byWorker map[int]workerResult
	fatal    error
}

// Effective capacity prevents a one-GPU team from losing useful sequential
// peer handoffs merely because the global limit is higher than one.
func workerCapacity(spec TeamSpec, workers []int) int {
	parallel, local := schedulingLimits(spec)
	lanes := map[string]int{}
	for _, i := range workers {
		key := spec.Agents[i].lane
		if key == "" {
			key = spec.Agents[i].ProviderID
		}
		lanes[key]++
	}
	n := 0
	for key, count := range lanes {
		if key == "local" {
			if count > local {
				count = local
			}
			n += count
		} else {
			n++
		}
	}
	if n > parallel {
		n = parallel
	}
	return n
}

// Each wave processes independent jobs with a global cap and separate provider
// lanes. A fatal failure cancels siblings. Lane acquisition precedes global
// acquisition so queued local workers don't monopolize global slots.
func runWorkerWave(ctx context.Context, spec TeamSpec, workers []int, work func(context.Context, int) (string, error), fatal func(int, error) bool) waveResults {
	parallel, local := schedulingLimits(spec)
	waveCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	global := make(chan struct{}, parallel)
	lanes := make(map[string]chan struct{})
	laneKey := func(i int) string {
		if spec.Agents[i].lane != "" {
			return spec.Agents[i].lane
		}
		return spec.Agents[i].ProviderID
	}
	for _, i := range workers {
		key := laneKey(i)
		if lanes[key] == nil {
			slots := 1
			if key == "local" {
				slots = local
			}
			lanes[key] = make(chan struct{}, slots)
		}
	}
	result := waveResults{byWorker: make(map[int]workerResult, len(workers))}
	var mu sync.Mutex
	var wg sync.WaitGroup
	acquire := func(ch chan struct{}) bool {
		select {
		case <-waveCtx.Done():
			return false
		case ch <- struct{}{}:
			return true
		}
	}
	for _, i := range workers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			started := time.Now()
			lane := lanes[laneKey(i)]
			if !acquire(lane) {
				return
			}
			defer func() { <-lane }()
			if !acquire(global) {
				return
			}
			defer func() { <-global }()
			if waveCtx.Err() != nil {
				return
			}
			trace(waveCtx, "scheduler.slot", fmt.Sprintf("agent=%d queue_ms=%d", i, time.Since(started).Milliseconds()))
			text, err := work(waveCtx, i)
			mu.Lock()
			defer mu.Unlock()
			result.byWorker[i] = workerResult{text, err}
			if fatal(i, err) && result.fatal == nil {
				result.fatal = err
				cancel()
			}
		}(i)
	}
	wg.Wait()
	return result
}
