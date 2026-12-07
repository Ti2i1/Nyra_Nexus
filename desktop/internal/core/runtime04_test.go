package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSnapshotSearchAndLineRead(t *testing.T) {
	tools := &projectTools{files: map[string]string{"b.go": "package b\n// FIX ME\n", "a.go": "package a\n// fix me\nfunc a(){}"}}
	result, e := tools.call(projectToolRequest{Name: "search_files", Query: "FIX me"})
	if e != nil || !strings.Contains(result, "a.go:2:") || !strings.Contains(result, "b.go:2:") || strings.Index(result, "a.go") > strings.Index(result, "b.go") {
		t.Fatal(result, e)
	}
	result, e = tools.call(projectToolRequest{Name: "read_lines", Path: "a.go", Start: 2, End: 3})
	if e != nil || result != "2: // fix me\n3: func a(){}" {
		t.Fatal(result, e)
	}
	for _, req := range []projectToolRequest{{Name: "search_files", Query: ""}, {Name: "search_files", Path: "../outside", Query: "fix"}, {Name: "read_lines", Path: "../outside", Start: 1, End: 1}, {Name: "read_lines", Path: "a.go", Start: 0, End: 2}, {Name: "read_lines", Path: "a.go", Start: 2, End: 4}, {Name: "read_file", Path: "a.go", Query: "ignored"}} {
		if _, e = tools.call(req); e == nil {
			t.Fatalf("accepted invalid request %+v", req)
		}
	}
	tools.files["many.go"] = strings.Repeat("match\n", 200)
	result, e = tools.call(projectToolRequest{Name: "search_files", Query: "match"})
	if e != nil || !strings.Contains(result, "limit reached") || strings.Count(result, "many.go:") != 12 {
		t.Fatal(result, e)
	}
}

func TestWorkerFailureModes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		allow   bool
		failure error
		status  string
		calls   int
	}{{"strict", false, &retryError{"limit"}, "failed", 2}, {"continue", true, &retryError{"limit"}, "completed_with_errors", 6}, {"authentication", true, providerHTTPError(401), "failed", 2}, {"permission", true, errors.New("denied"), "failed", 2}} {
		t.Run(tc.name, func(t *testing.T) {
			s := sampleTeam()
			s.ContinueOnWorkerFailure = tc.allow
			r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5), MaxCalls: 6}}
			r.perform(context.Background(), s, "goal", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
				if i == 1 {
					return "", tc.failure
				}
				if i == 0 && strings.Contains(p, "Review the actual team contributions") && tc.status == "completed_with_errors" && !strings.Contains(p, "round 1 failed") {
					t.Fatal("missing failure report in synthesis")
				}
				return "ROLE: Developer\nanswer", nil
			}, nil)
			v := r.snapshot()
			if v.Status != tc.status || v.Calls != tc.calls {
				t.Fatalf("%s %d", v.Status, v.Calls)
			}
			if tc.status == "completed_with_errors" && (v.FailedPhases != 1 || v.Agents[1].Status != "failed" || v.Report == "") {
				t.Fatal("partial result mislabeled")
			}
		})
	}
}
func TestAllWorkersFailedNoSynthesis(t *testing.T) {
	s := sampleTeam()
	s.ContinueOnWorkerFailure = true
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	r.perform(context.Background(), s, "goal", "", func(_ context.Context, i int, _ string, _ func(string)) (string, error) {
		if i > 0 {
			return "", &retryError{"fixture"}
		}
		return "plan", nil
	}, nil)
	v := r.snapshot()
	if v.Status != "failed" || v.Calls != 5 || v.Report != "" || v.FailedPhases != 4 {
		t.Fatalf("%+v", v)
	}
}
func TestModelCallHardBudget(t *testing.T) {
	s := sampleTeam()
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5), MaxCalls: 2}}
	r.perform(context.Background(), s, "goal", "", func(context.Context, int, string, func(string)) (string, error) { return "answer", nil }, nil)
	if v := r.snapshot(); v.Calls != 2 || v.Status != "failed" {
		t.Fatal(v)
	}
}
func TestCorrelatedDebugConcurrent(t *testing.T) {
	var d debugLog
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				d.addFor("agent", "request", "metadata", "run", fmt.Sprint(i))
			}
		}(i)
	}
	wg.Wait()
	v := d.snapshot()
	if len(v) != 300 || v[0].Sequence != 101 || v[299].Sequence != 400 {
		t.Fatalf("sequence %d %d %d", len(v), v[0].Sequence, v[299].Sequence)
	}
	for i, row := range v {
		if row.Sequence != uint64(i+101) || row.RunID != "run" || row.RequestID == "" {
			t.Fatal(row)
		}
	}
}

// A real local HTTP transport with deterministic responses, not a real LLM.
// Reproduce the observed 1024-token reasoning-only failure, retry the same
// lead, dispatch four workers, give one a read-only search tool, then synthesize.
func TestTeamHTTPRecoveryToolAndSynthesis(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer fixture-key" {
			t.Error("auth/path")
			w.WriteHeader(401)
			return
		}
		var body struct {
			Messages  []ChatMessage `json:"messages"`
			MaxTokens int           `json:"max_tokens"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Messages) != 1 || body.MaxTokens != 1024 {
			t.Error("bad body")
			w.WriteHeader(400)
			return
		}
		prompt := body.Messages[0].Content
		w.Header().Set("Content-Type", "text/event-stream")
		if calls == 1 {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"private fixture\"},\"finish_reason\":\"length\"}],\"usage\":{\"prompt_tokens\":135,\"completion_tokens\":1024,\"total_tokens\":1159}}\n\ndata: [DONE]\n\n")
			return
		}
		text := "ROLE: Worker\nWORKER_RESULT"
		switch calls {
		case 2:
			if !strings.Contains(prompt, "Prior attempt did not finish") {
				t.Error("no corrective retry")
			}
			text = "LEAD_PLAN"
		case 3:
			if !strings.Contains(prompt, "LEAD_PLAN") {
				t.Error("missing plan")
			}
			text = `NYRA_TOOL {"name":"search_files","query":"SOURCE_MARKER"}`
		case 4:
			if !strings.Contains(prompt, "main.go:1: SOURCE_MARKER") {
				t.Error("search result not delivered")
			}
		case 8:
			if !strings.Contains(prompt, "WORKER_RESULT") {
				t.Error("no worker handoff")
			}
			text = "SYNTHESIS"
		}
		event, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": text}, "finish_reason": "stop"}}})
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", event)
	}))
	defer server.Close()
	s := sampleTeam()
	s.MaxTokens = 1024
	s.Retries = 1
	s.ToolCalls = 1
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5), MaxCalls: 18}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r.perform(ctx, s, "goal", "", func(ctx context.Context, _ int, p string, progress func(string)) (string, error) {
		return teamCompletion(ctx, Provider{Endpoint: server.URL + "/v1", Model: "fixture"}, "fixture-key", p, s.MaxTokens, progress, func(s string) string { return s })
	}, nil, &projectTools{files: map[string]string{"main.go": "SOURCE_MARKER"}})
	v := r.snapshot()
	if v.Status != "completed" || v.Calls != 8 || v.Report != "SYNTHESIS" || v.ToolActions != 1 {
		t.Fatalf("status=%s calls=%d report=%q tools=%d error=%s", v.Status, v.Calls, v.Report, v.ToolActions, v.Error)
	}
}
