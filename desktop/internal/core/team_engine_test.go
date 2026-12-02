package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func sampleTeam() TeamSpec {
	t := TeamSpec{Name: "Fixture team", MaxTokens: 512, Rounds: 1}
	for i := 0; i < 5; i++ {
		t.Agents = append(t.Agents, AgentSpec{Name: fmt.Sprintf("Agent %d", i), ProviderID: strings.Repeat("a", 32), Role: "Auto"})
	}
	return t
}
func TestTeamHandoffsAndSelfAssignedRoles(t *testing.T) {
	spec := sampleTeam()
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	var sequence []int
	checkpoints := 0
	r.perform(context.Background(), spec, "inventory parser", "fixture context", func(ctx context.Context, i int, prompt string, progress func(string)) (string, error) {
		sequence = append(sequence, i)
		if i > 0 && !strings.Contains(prompt, "LEAD_PLAN_MARKER") {
			t.Fatal("lead's plan missing")
		}
		if i == 2 && !strings.Contains(prompt, "WORKER_1_MARKER") {
			t.Fatal("first worker response missing")
		}
		if len(sequence) == 6 && !strings.Contains(prompt, "WORKER_4_MARKER") {
			t.Fatal("last response missing from final review")
		}
		progress("actual fixture delta")
		if i == 0 && len(sequence) == 1 {
			return "LEAD_PLAN_MARKER", nil
		}
		return fmt.Sprintf("ROLE: Reviewer\nWORKER_%d_MARKER", i), nil
	}, func() { checkpoints++ })
	v := r.snapshot()
	if v.Status != "completed" || v.Calls != 6 || len(sequence) != 6 || sequence[0] != 0 || sequence[5] != 0 || checkpoints != 6 || v.Agents[1].Role != "Reviewer" || v.Report == "" {
		t.Fatalf("unexpected result: %+v, %v", v, sequence)
	}
	found := false
	for _, e := range v.Events {
		if e.From == 1 && e.To == 2 && e.Kind == "handoff" {
			found = true
		}
	}
	if !found {
		t.Fatal("no actual handoff")
	}
	v.Agents[0].Name = "changed"
	if r.snapshot().Agents[0].Name == "changed" {
		t.Fatal("snapshot aliases runtime")
	}
}
func TestTeamFailureAndCancellation(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
		calls := 0
		r.perform(ctx, sampleTeam(), "goal", "", func(context.Context, int, string, func(string)) (string, error) {
			calls++
			if cancelled {
				cancel()
				return "", context.Canceled
			}
			return "", errors.New("fixture failure")
		}, nil)
		cancel()
		v := r.snapshot()
		want := "failed"
		if cancelled {
			want = "cancelled"
		}
		if v.Status != want || calls != 1 || v.Agents[0].Status != "failed" || v.Report != "" {
			t.Fatalf("%+v", v)
		}
	}
}
func TestTeamValidationAndFrameBudget(t *testing.T) {
	s := sampleTeam()
	if err := validateTeam(s); err != nil {
		t.Fatal(err)
	}
	s.Agents[1].Name = s.Agents[0].Name
	if validateTeam(s) == nil {
		t.Fatal("duplicate names accepted")
	}
	s = sampleTeam()
	for len(s.Agents) < 8 {
		s.Agents = append(s.Agents, AgentSpec{Name: fmt.Sprint(len(s.Agents)), ProviderID: strings.Repeat("b", 32)})
	}
	s.Rounds = 2
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 8)}}
	r.perform(context.Background(), s, strings.Repeat("<", 4000), strings.Repeat("<", 6000), func(context.Context, int, string, func(string)) (string, error) {
		return strings.Repeat("<", 32768), nil
	}, nil)
	data, err := json.Marshal(r.snapshot())
	if err != nil || len(data) > 480*1024 {
		t.Fatalf("oversized run frame %d: %v", len(data), err)
	}
}
func TestTeamSSEAndJSONTransport(t *testing.T) {
	for _, stream := range []bool{false, true} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer fixture" {
				t.Error("bad endpoint/auth")
				w.WriteHeader(401)
				return
			}
			if stream {
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hello \"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"world\"}}]}\n\ndata: [DONE]\n\n")
			} else {
				fmt.Fprint(w, `{"choices":[{"message":{"content":"hello world"}}]}`)
			}
		}))
		out, err := teamCompletion(context.Background(), Provider{Endpoint: server.URL + "/v1", Model: "fixture"}, "fixture", "goal", 128, func(string) {}, func(s string) string { return s })
		server.Close()
		if err != nil || out != "hello world" {
			t.Fatalf("stream %v: %q %v", stream, out, err)
		}
	}
}
func TestIncompleteStreamAndEndpointAllowlist(t *testing.T) {
	_, err := readTeamStream(strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n"), func(string) {}, func(s string) string { return s })
	if err == nil {
		t.Fatal("accepted incomplete stream")
	}
	for _, s := range []string{"https://evil.example/v1", "https://api.openai.com/v1?foo=x", "http://192.168.1.1:8080/v1", "https://api.openai.com.evil.example/v1"} {
		if _, err = approvedEndpoint(s); err == nil {
			t.Fatalf("accepted %s", s)
		}
	}
	for _, s := range []string{"https://api.anthropic.com/v1", "https://api.openai.com/v1", "https://api.x.ai/v1", "https://generativelanguage.googleapis.com/v1beta/openai", "http://127.0.0.1:1337/v1"} {
		if _, err = approvedEndpoint(s); err != nil {
			t.Fatalf("rejected %s: %v", s, err)
		}
	}
}
func TestTeamTransportCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(100 * time.Millisecond):
		}
	}))
	defer server.Close()
	if _, err := teamCompletion(ctx, Provider{Endpoint: server.URL + "/v1", Model: "fixture"}, "", "goal", 128, func(string) {}, func(s string) string { return s }); err == nil {
		t.Fatal("cancelled call accepted")
	}
}
func TestCredentialRedactionAcrossChunks(t *testing.T) {
	keys := []string{"secret-key", "second"}
	for _, s := range []string{"result sec", "result secret-", "result secret-key", "result second"} {
		out := redactKeys(s, keys, true)
		if strings.Contains(out, "sec") || strings.Contains(out, "second") {
			t.Fatalf("leaked key fragment: %s", out)
		}
	}
	if out := redactKeys("result secret-key", keys, false); out != "result [redacted]" {
		t.Fatal(out)
	}
}
func TestHostCounters(t *testing.T) {
	m := systemMeter{}
	a := m.sample()
	time.Sleep(20 * time.Millisecond)
	b := m.sample()
	if a.At == "" || b.CoreHeap == 0 || b.CPU != nil && (*b.CPU < 0 || *b.CPU > 100) || b.RAMUsed > b.RAMTotal {
		t.Fatalf("bad samples %+v %+v", a, b)
	}
}
