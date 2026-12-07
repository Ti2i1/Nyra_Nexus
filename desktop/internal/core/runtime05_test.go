package core

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestAdaptiveLeadCanWorkAlone(t *testing.T) {
	s := sampleTeam()
	s.Adaptive = true
	s.Parallelism = 4
	s.LocalSlots = 1
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	r.perform(context.Background(), s, "goal", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
		if i != 0 {
			t.Fatal("idle worker invoked")
		}
		if !strings.Contains(p, "WORKERS: none") {
			t.Fatal("missing direct selection protocol")
		}
		return "WORKERS: none\nDIRECT_RESULT", nil
	}, nil)
	v := r.snapshot()
	if v.Status != "completed" || v.Calls != 1 || v.Report != "DIRECT_RESULT" {
		t.Fatal(v)
	}
	for _, a := range v.Agents[1:] {
		if a.Status != "idle" || a.Calls != 0 {
			t.Fatal(a)
		}
	}
}
func TestAdaptiveSelectionProtocol(t *testing.T) {
	for _, x := range []string{"WORKERS: 0\nplan", "WORKERS: 9\nplan", "WORKERS: 1,1\nplan", "WORKERS: 1\n", "not a plan"} {
		if _, _, ok := parseWorkerSelection(x, 5); ok {
			t.Fatal(x)
		}
	}
	w, body, ok := parseWorkerSelection("WORKERS: 1,3\nplan", 5)
	if !ok || len(w) != 2 || w[0] != 1 || w[1] != 3 || body != "plan" {
		t.Fatal(w, body, ok)
	}
}
func TestAdaptiveParallelProviderLanes(t *testing.T) {
	s := sampleTeam()
	s.Adaptive = true
	s.Parallelism = 4
	s.LocalSlots = 1
	s.Rounds = 2
	s.Agents[1].lane = "local"
	s.Agents[2].lane = "local"
	s.Agents[3].lane = "https://one"
	s.Agents[4].lane = "https://two"
	var mu sync.Mutex
	active, peak, local := 0, 0, 0
	bad := false
	var calls atomic.Int32
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	r.perform(context.Background(), s, "goal", "", func(ctx context.Context, i int, p string, _ func(string)) (string, error) {
		if i == 0 {
			if calls.Add(1) == 1 {
				return "WORKERS: 1,2,3\nPLAN", nil
			}
			if !strings.Contains(p, "RESULT_3") {
				t.Error("missing worker result")
			}
			return "final", nil
		}
		if i == 4 {
			t.Error("unselected worker invoked")
		}
		if !strings.Contains(p, "PLAN") {
			t.Error("missing lead plan")
		}
		mu.Lock()
		active++
		if active > peak {
			peak = active
		}
		if i == 1 || i == 2 {
			local++
			if local > 1 {
				bad = true
			}
		}
		mu.Unlock()
		time.Sleep(35 * time.Millisecond)
		mu.Lock()
		active--
		if i == 1 || i == 2 {
			local--
		}
		mu.Unlock()
		return fmt.Sprintf("ROLE: Engineer\nRESULT_%d", i), nil
	}, nil)
	v := r.snapshot()
	if v.Status != "completed" || v.Calls != 8 || v.PeakCalls < 2 || peak < 2 || bad || v.Agents[4].Status != "idle" || v.ActiveCalls != 0 {
		t.Fatalf("status=%s calls=%d peak=%d fixturePeak=%d localOverlap=%t", v.Status, v.Calls, v.PeakCalls, peak, bad)
	}
}
func TestParallelFatalCancelsSibling(t *testing.T) {
	s := sampleTeam()
	s.Parallelism = 4
	s.LocalSlots = 2
	for i := 1; i < len(s.Agents); i++ {
		s.Agents[i].lane = fmt.Sprint(i)
	}
	var entered atomic.Int32
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	r.perform(ctx, s, "goal", "", func(ctx context.Context, i int, p string, _ func(string)) (string, error) {
		if i == 0 {
			return "plan", nil
		}
		entered.Add(1)
		if i == 1 {
			for entered.Load() < 2 && ctx.Err() == nil {
				time.Sleep(time.Millisecond)
			}
			return "", providerHTTPError(401)
		}
		<-ctx.Done()
		return "", ctx.Err()
	}, nil)
	v := r.snapshot()
	if v.Status != "failed" || !strings.Contains(v.Error, "401") || v.ActiveCalls != 0 {
		t.Fatal(v.Status, v.Error, v.ActiveCalls)
	}
}
func TestContinuousCampaignStopsOnRepeatedProposal(t *testing.T) {
	s := sampleTeam()
	s.Agents = s.Agents[:1]
	s.Continuous = true
	s.CycleLimit = 0
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 1), CycleMaxCalls: 1}}
	r.perform(context.Background(), s, "goal", "", func(ctx context.Context, i int, p string, _ func(string)) (string, error) {
		return "same proposal", nil
	}, nil)
	v := r.snapshot()
	if v.Status != "stalled" || v.Calls != 2 || v.Cycle != 2 {
		t.Fatal(v.Status, v.Calls, v.Cycle)
	}
}
func TestContinuousCampaignCancellation(t *testing.T) {
	s := sampleTeam()
	s.Agents = s.Agents[:1]
	s.Continuous = true
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 1)}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r.perform(ctx, s, "goal", "", func(context.Context, int, string, func(string)) (string, error) { cancel(); return "partial", nil }, nil)
	if v := r.snapshot(); v.Status != "cancelled" || v.Calls != 1 {
		t.Fatal(v.Status, v.Calls)
	}
}
func TestContinuousFiniteCycleLimit(t *testing.T) {
	s := sampleTeam()
	s.Agents = s.Agents[:1]
	s.Continuous = true
	s.CycleLimit = 2
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 1), CycleMaxCalls: 1, MaxCalls: 2}}
	n := 0
	r.perform(context.Background(), s, "goal", "", func(_ context.Context, _ int, p string, _ func(string)) (string, error) {
		n++
		if n == 2 && !strings.Contains(p, "first proposal") {
			t.Error("previous proposal absent")
		}
		if n == 1 {
			return "first proposal", nil
		}
		return "second proposal", nil
	}, nil)
	v := r.snapshot()
	if v.Status != "completed" || v.Calls != 2 || v.Cycle != 2 || v.Report != "second proposal" {
		t.Fatal(v.Status, v.Calls, v.Report)
	}
}
func TestSourceCatalogAndLargerSnapshot(t *testing.T) {
	root, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"README.md", "go.mod", "source.go", ".env", "credentials.json", "node_modules/skipped.js", "dist/output.js"} {
		p := filepath.Join(root, filepath.FromSlash(name))
		if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			t.Fatal(e)
		}
		text := "example"
		if name == "source.go" {
			text = strings.Repeat("source line\n", 2000)
		}
		if e = os.WriteFile(p, []byte(text), 0600); e != nil {
			t.Fatal(e)
		}
	}
	c, e := catalogSource(root)
	if e != nil || len(c.Files) != 3 {
		t.Fatal(c, e)
	}
	tfs, e := snapshotProjectFiles(root, []string{"source.go", "go.mod"})
	if e != nil {
		t.Fatal(e)
	}
	result, e := tfs.call(projectToolRequest{Name: "read_lines", Path: "source.go", Start: 1200, End: 1202})
	if e != nil || !strings.Contains(result, "1200: source line") {
		t.Fatal(result, e)
	}
	if !strings.Contains(tfs.evidence(), "go.mod") {
		t.Fatal("no actual source evidence")
	}
}
func TestProviderMonitorMetadataAndInference(t *testing.T) {
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		if r.Header.Get("Authorization") != "Bearer key" {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":"fixture"}]}`)
	}))
	defer server.Close()
	p := Provider{ID: "p", Endpoint: server.URL + "/v1", Model: "fixture", Enabled: true}
	m := providerMonitor{}
	m.inspect(p, "key", true, nil)
	var st ProviderStatus
	for i := 0; i < 100; i++ {
		st = m.inspect(p, "key", true, nil)
		if st.State == "ready" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if st.State != "ready" || st.LastInference != "" || n.Load() != 1 {
		t.Fatal(st, n.Load())
	}
	done := m.begin(p)
	if m.inspect(p, "key", false, nil).Active != 1 {
		t.Fatal("missing active call")
	}
	done(nil, 10*time.Millisecond)
	st = m.inspect(p, "key", false, nil)
	if st.Successes != 1 || st.Active != 0 || st.LastInference != "success" {
		t.Fatal(st)
	}
	m.invalidate(p.ID)
	m.inspect(p, "wrong", true, nil)
	for i := 0; i < 100; i++ {
		st = m.inspect(p, "wrong", true, nil)
		if st.State == "auth required" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if st.State != "auth required" {
		t.Fatal(st)
	}
}
func TestExplicitSSETerminalEOF(t *testing.T) {
	text, e := readCompletionStream(context.Background(), strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"answer\"},\"finish_reason\":\"stop\"}]}\n\n"), nil, func(s string) string { return s })
	if e != nil || text != "answer" {
		t.Fatal(text, e)
	}
	_, e = readCompletionStream(context.Background(), strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"partial\"},\"finish_reason\":\"length\"}]}\n\n"), nil, func(s string) string { return s })
	if !canRetry(e) {
		t.Fatal(e)
	}
}

func TestOneLocalSlotPreservesSequentialHandoffs(t *testing.T) {
	s := sampleTeam()
	s.Parallelism = 4
	s.LocalSlots = 1
	for i := range s.Agents {
		s.Agents[i].lane = "local"
	}
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	r.perform(context.Background(), s, "goal", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
		if i == 2 && !strings.Contains(p, "WORKER_1") {
			t.Fatal("single lane lost sequential handoff")
		}
		return fmt.Sprintf("WORKER_%d", i), nil
	}, nil)
	if v := r.snapshot(); v.Status != "completed" || v.PeakCalls != 1 {
		t.Fatal(v.Status, v.PeakCalls)
	}
}
