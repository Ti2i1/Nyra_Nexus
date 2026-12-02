package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReasoningOnlyLengthAndMetrics(t *testing.T) {
	ctx, m := collectMetrics(context.Background(), time.Now())
	var traces []string
	ctx = context.WithValue(ctx, traceKey{}, func(k, d string) { traces = append(traces, k+":"+d) })
	data := "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"private reasoning fixture\"}}]}\n\ndata: {\"choices\":[{\"delta\":{},\"finish_reason\":\"length\"}]}\n\ndata: {\"choices\":[],\"usage\":{\"prompt_tokens\":135,\"completion_tokens\":1024,\"total_tokens\":1159}}\n\ndata: [DONE]\n\n"
	var preview string
	out, err := readCompletionStream(ctx, strings.NewReader(data), func(s string) { preview = s }, func(s string) string { return s })
	if out != "" || !canRetry(err) || preview != "" {
		t.Fatalf("unexpected result %q %v preview=%q", out, err, preview)
	}
	if m.value.FinishReason != "length" || !m.value.HasFirstDelta || m.value.ReasoningBytes == 0 || !m.value.UsageReported || m.value.TotalTokens != 1159 {
		t.Fatalf("incorrect metadata %+v", m.value)
	}
	if strings.Contains(strings.Join(traces, " "), "private reasoning fixture") {
		t.Fatal("raw reasoning entered debug log")
	}
}
func TestTruncatedVisibleAnswerNotAccepted(t *testing.T) {
	ctx, m := collectMetrics(context.Background(), time.Now())
	s := "data: {\"choices\":[{\"delta\":{\"content\":\"partial source\"},\"finish_reason\":\"length\"}]}\n\ndata: [DONE]\n\n"
	out, e := readCompletionStream(ctx, strings.NewReader(s), nil, func(s string) string { return s })
	if out != "" || !canRetry(e) || m.value.VisibleBytes != len("partial source") {
		t.Fatalf("accepted truncated answer: %q %v %+v", out, e, m.value)
	}
}
func TestRetryContinuesWithoutRestartingTeam(t *testing.T) {
	spec := sampleTeam()
	spec.Retries = 1
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	calls := []int{}
	r.perform(context.Background(), spec, "goal", "", func(ctx context.Context, i int, prompt string, progress func(string)) (string, error) {
		calls = append(calls, i)
		if len(calls) == 1 {
			return "", &retryError{"output token limit reached"}
		}
		if len(calls) == 2 && !strings.Contains(prompt, "concise complete final answer") {
			t.Fatal("retry prompt unchanged")
		}
		return "ROLE: Developer\nanswer", nil
	}, nil)
	v := r.snapshot()
	if v.Status != "completed" || v.Calls != 7 || calls[0] != 0 || calls[1] != 0 || calls[2] != 1 || calls[6] != 0 {
		t.Fatalf("run: %s %v", v.Status, calls)
	}
	found := false
	for _, e := range v.Events {
		if e.Kind == "retry" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing retry event")
	}
}
func TestNoRetryAuthOrCancellation(t *testing.T) {
	for _, err := range []error{providerHTTPError(401), providerHTTPError(403), errors.New("malformed response"), context.Canceled} {
		if canRetry(err) {
			t.Fatalf("unexpected retry: %v", err)
		}
	}
	for _, code := range []int{429, 500, 503} {
		if !canRetry(providerHTTPError(code)) {
			t.Fatalf("not retryable: %d", code)
		}
	}
	spec := sampleTeam()
	spec.Retries = 2
	ctx, cancel := context.WithCancel(context.Background())
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	r.perform(ctx, spec, "goal", "", func(context.Context, int, string, func(string)) (string, error) {
		cancel()
		return "", &retryError{"fixture"}
	}, nil)
	if r.snapshot().Calls != 1 || r.snapshot().Status != "cancelled" {
		t.Fatal("cancelled call retried")
	}
}
func TestLocalOptionsAndStreamFixture(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p map[string]any
		if json.NewDecoder(r.Body).Decode(&p) != nil {
			t.Error("bad body")
		}
		opts, _ := p["chat_template_kwargs"].(map[string]any)
		usage, _ := p["stream_options"].(map[string]any)
		if opts["enable_thinking"] != false || usage["include_usage"] != true || p["max_tokens"] != float64(8192) || p["stream"] != true {
			t.Errorf("unexpected settings: %+v", p)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hello\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	p := Provider{Endpoint: server.URL + "/v1", Model: "fixture", Thinking: "off", ReportUsage: true, TimeoutSeconds: 60}
	text, e := completeChat(context.Background(), p.Endpoint, p.Model, "", []ChatMessage{{"user", "hi"}}, 8192, p, func(string) {})
	if e != nil || text != "hello" {
		t.Fatalf("chat: %q %v", text, e)
	}
}
func TestCodexEventFixtures(t *testing.T) {
	id := func(s string) string { return s }
	ctx, m := collectMetrics(context.Background(), time.Now())
	text, err := readCodexEvents(ctx, strings.NewReader("{\"type\":\"item.completed\",\"item\":{\"type\":\"agent_message\",\"text\":\"proposal\"}}\n{\"type\":\"turn.completed\",\"usage\":{\"input_tokens\":5,\"output_tokens\":2}}\n"), nil, id)
	if err != nil || text != "proposal" || m.value.TotalTokens != 7 {
		t.Fatalf("CLI parse %q %v %+v", text, err, m.value)
	}
	for _, s := range []string{`{"type":"item.started","item":{"type":"command_execution"}}`, `{"type":"turn.failed"}`, `{"type":"item.completed","item":{"type":"agent_message","text":"partial"}}`} {
		if _, e := readCodexEvents(ctx, strings.NewReader(s), nil, id); e == nil {
			t.Fatalf("accepted %s", s)
		}
	}
}
func TestDebugBound(t *testing.T) {
	var d debugLog
	for i := 0; i < 350; i++ {
		d.add("fixture", "event", fmt.Sprint(i))
	}
	s := d.snapshot()
	if len(s) != 300 || s[0].Detail != "50" {
		t.Fatalf("ring: %d %+v", len(s), s[0])
	}
	s[0].Detail = "changed"
	if d.snapshot()[0].Detail != "50" {
		t.Fatal("aliased snapshot")
	}
}

// Real SQLite integration tests; the user build runs these with locked dependencies.
func TestFolderProjectsAndProtectedCredentials(t *testing.T) {
	root := privateState(t)
	s, e := Open(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	dir := filepath.Join(t.TempDir(), "ordinary folder")
	p, e := s.Folder("ordinary", dir, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(dir, ".git")); !os.IsNotExist(e) {
		t.Fatal("git initialized unexpectedly")
	}
	file := filepath.Join(dir, "existing.txt")
	if e = os.WriteFile(file, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	q, e := s.Folder("ordinary", dir, false)
	if e != nil || p != q {
		t.Fatalf("duplicate registration: %v %+v %+v", e, p, q)
	}
	if _, e = s.Folder("ordinary", dir, true); e == nil {
		t.Fatal("existing folder overwritten")
	}
	b, e := os.ReadFile(file)
	if e != nil || string(b) != "keep" {
		t.Fatal("existing file changed")
	}
	profile, e := s.SaveProvider(Provider{Name: "local", Endpoint: "http://127.0.0.1:1337/v1", Model: "fixture", Thinking: "off", ReportUsage: true, TimeoutSeconds: 900})
	if e != nil {
		t.Fatal(e)
	}
	const key = "fixture-key-persist-123"
	if e = s.configureCredential(CredentialSettings{profile.ID, key, persistentCredentials}); e != nil {
		t.Fatal(e)
	}
	status, e := s.credentialStatus(profile.ID)
	if e != nil || !status.Configured || status.Remembered != persistentCredentials {
		t.Fatalf("credential status %+v %v", status, e)
	}
	if persistentCredentials {
		var cipher []byte
		if e = s.db.QueryRow("SELECT cipher FROM provider_secrets WHERE id=?", profile.ID).Scan(&cipher); e != nil || strings.Contains(string(cipher), key) {
			t.Fatal("plaintext or missing encrypted record")
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = Open(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	saved, e := s.provider(profile.ID)
	if e != nil || saved != profile {
		t.Fatalf("settings lost %+v %v", saved, e)
	}
	status, e = s.credentialStatus(profile.ID)
	if e != nil || status.Configured != persistentCredentials {
		t.Fatalf("reopen: %+v %v", status, e)
	}
	if persistentCredentials && s.keyFor(profile.ID, profile.Endpoint) != key {
		t.Fatal("protected key not restored")
	}
	if e = s.configureCredential(CredentialSettings{ID: profile.ID}); e != nil {
		t.Fatal(e)
	}
	if s.keyFor(profile.ID, profile.Endpoint) != "" {
		t.Fatal("credential not cleared")
	}
}
