package core

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Reachability and inference are distinct. A successful metadata or login check
// is not proof of working generation, and an expired sample is not live status.
type ProviderStatus struct {
	ID            string `json:"id"`
	State         string `json:"state"`
	CheckedAt     string `json:"checkedAt"`
	LatencyMS     int64  `json:"latencyMs"`
	Detail        string `json:"detail"`
	Active        int    `json:"active"`
	LastInference string `json:"lastInference"`
	InferenceAt   string `json:"inferenceAt"`
	LastCallMS    int64  `json:"lastCallMs"`
	Calls         int64  `json:"calls"`
	Successes     int64  `json:"successes"`
	Errors        int64  `json:"errors"`
}
type providerSample struct {
	status     ProviderStatus
	signature  string
	next       time.Time
	probing    bool
	generation uint64
}
type providerMonitor struct {
	mu      sync.Mutex
	items   map[string]*providerSample
	probing int
	serial  uint64
}

func providerSignature(p Provider) string { return p.Endpoint + "\n" + p.Model }
func (m *providerMonitor) item(p Provider) *providerSample {
	if m.items == nil {
		m.items = map[string]*providerSample{}
	}
	v := m.items[p.ID]
	if v == nil || v.signature != providerSignature(p) {
		m.serial++
		v = &providerSample{signature: providerSignature(p), generation: m.serial, status: ProviderStatus{ID: p.ID, State: "unknown"}}
		m.items[p.ID] = v
	}
	return v
}
func (m *providerMonitor) invalidate(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
}
func (m *providerMonitor) begin(p Provider) func(error, time.Duration) {
	m.mu.Lock()
	v := m.item(p)
	v.status.Active++
	v.status.Calls++
	m.mu.Unlock()
	return func(e error, d time.Duration) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.items[p.ID] != v {
			return
		}
		v.status.Active--
		v.status.LastCallMS = d.Milliseconds()
		v.status.InferenceAt = time.Now().UTC().Format(time.RFC3339Nano)
		if e == nil {
			v.status.LastInference = "success"
			v.status.Successes++
		} else {
			v.status.LastInference = failureClass(e)
			v.status.Errors++
		}
	}
}
func (m *providerMonitor) inspect(p Provider, key string, probe bool, debug *debugLog) ProviderStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := m.item(p)
	now := time.Now()
	if !p.Enabled {
		copy := v.status
		copy.State = "disabled"
		return copy
	}
	// Only local HTTP metadata probes happen automatically; never trigger a paid
	// generation, external API request or Codex session through health polling.
	if probe && strings.HasPrefix(p.Endpoint, "http://") && !v.probing && m.probing < 4 && !now.Before(v.next) {
		v.probing = true
		m.probing++
		v.next = now.Add(30 * time.Second)
		if v.status.State == "unknown" {
			v.status.State = "checking"
		}
		go func() {
			start := time.Now()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			check, e := checkProviderTraced(ctx, p.Endpoint, key)
			m.mu.Lock()
			defer m.mu.Unlock()
			m.probing--
			if m.items[p.ID] != v {
				return
			}
			v.probing = false
			previousState := v.status.State
			v.status.CheckedAt = time.Now().UTC().Format(time.RFC3339Nano)
			v.status.LatencyMS = time.Since(start).Milliseconds()
			v.status.Detail = "Metadata check; not generation"
			if e != nil {
				v.status.State = "unavailable"
				v.status.Detail = failureClass(e)
				if failureClass(e) == "authentication" {
					v.status.State = "auth required"
				}
			} else {
				v.status.State = "model missing"
				for _, model := range check.Models {
					if model == p.Model {
						v.status.State = "ready"
						break
					}
				}
			}
			if debug != nil && previousState != v.status.State {
				debug.add("providers", "health", fmt.Sprintf("profile=%s state=%s elapsed_ms=%d", p.ID, v.status.State, v.status.LatencyMS))
			}
		}()
	}
	return v.status
}
func (s *Store) ProviderStatuses(ids []string) ([]ProviderStatus, error) {
	if len(ids) > 32 {
		return nil, fmt.Errorf("at most 32 provider status entries")
	}
	out := make([]ProviderStatus, 0, len(ids))
	seen := map[string]bool{}
	probe := !s.teamBusy()
	s.chat.mu.Lock()
	probe = probe && s.chat.job.Status != "running"
	s.chat.mu.Unlock()
	for _, id := range ids {
		if seen[id] || len(id) != 32 {
			continue
		}
		seen[id] = true
		p, e := s.provider(id)
		if e != nil {
			continue
		}
		key := ""
		if probe && strings.HasPrefix(p.Endpoint, "http://") {
			key = s.keyFor(id, p.Endpoint)
		}
		out = append(out, s.providerMonitor.inspect(p, key, probe, &s.debug))
	}
	return out, nil
}

// Record an explicit user-requested check of a saved profile. A temporary
// credential typed into an unsaved draft is not proof that the saved one works.
func (m *providerMonitor) record(p Provider, check ProviderCheck, e error, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := m.item(p)
	v.status.CheckedAt = time.Now().UTC().Format(time.RFC3339Nano)
	v.status.LatencyMS = d.Milliseconds()
	v.next = time.Now().Add(30 * time.Second)
	if e != nil {
		v.status.State = "unavailable"
		v.status.Detail = failureClass(e)
		if failureClass(e) == "authentication" {
			v.status.State = "auth required"
		}
		return
	}
	if p.Endpoint == "codex://local" {
		v.status.State = "login detected"
		v.status.Detail = "CLI login only; no generation"
		return
	}
	v.status.State = "model missing"
	v.status.Detail = "Metadata check; not generation"
	for _, model := range check.Models {
		if model == p.Model {
			v.status.State = "ready"
			break
		}
	}
}
