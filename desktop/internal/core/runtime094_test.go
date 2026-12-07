package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDebugReportReplaceAndNoClobber(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Nyra-debug.json")
	if e := WriteDebugReport(p, []byte(`{"old":true}`), false); e != nil {
		t.Fatal(e)
	}
	if e := WriteDebugReport(p, []byte(`{"bad":true}`), false); e == nil {
		t.Fatal("overwrote without permission")
	}
	if v, _ := os.ReadFile(p); string(v) != `{"old":true}` {
		t.Fatal(string(v))
	}
	if e := WriteDebugReport(p, []byte(`{"new":true}`), true); e != nil {
		t.Fatal(e)
	}
	if v, _ := os.ReadFile(p); string(v) != `{"new":true}` {
		t.Fatal(string(v))
	}
	files, _ := os.ReadDir(filepath.Dir(p))
	if len(files) != 1 {
		t.Fatal(files)
	}
	if e := WriteDebugReport(filepath.Dir(p), []byte("x"), true); e == nil {
		t.Fatal("overwrote directory")
	}
}
func TestCodexQuotaAndInterruptClassification(t *testing.T) {
	id := func(s string) string { return s }
	for _, tc := range []struct{ event, want string }{
		{`{"type":"error","message":"You've hit your usage limit. private fixture"}`, "provider_quota"},
		{`{"type":"turn.failed","error":{"code":"rate_limit_exceeded","message":"private fixture"}}`, "provider_rate_limit"},
		{`{"type":"turn.failed"}`, "cli_failed_turn"},
		{`{"type":"item.completed","item":{"type":"agent_message","text":"partial"}}`, "cli_incomplete"},
	} {
		_, e := readCodexEvents(context.Background(), strings.NewReader(tc.event), nil, id)
		if failureClass(e) != tc.want || canRetry(e) || strings.Contains(e.Error(), "private fixture") {
			t.Fatalf("%s: %v", tc.want, e)
		}
	}
	e := codexExitFailure(int(uint32(0xc000013a)), &providerFailure{"cli_incomplete", "incomplete"}, errors.New("exit"), "")
	if failureClass(e) != "cli_interrupted" || canRetry(e) {
		t.Fatal(e)
	}
	e = codexExitFailure(1, &providerFailure{"cli_incomplete", "incomplete"}, errors.New("exit"), "usage_limit_reached private fixture")
	if failureClass(e) != "provider_quota" || strings.Contains(e.Error(), "private fixture") {
		t.Fatal(e)
	}
}
func TestStreamErrorClassificationAndLocalRetry(t *testing.T) {
	for _, tc := range []struct {
		s, want string
		retry   bool
	}{
		{`data: {broken`, "retryable", true},
		{`data: {"error":{"message":"private fixture"}}`, "retryable", true},
		{`data: {"error":{"code":"insufficient_quota","message":"private fixture"}}`, "provider_quota", false},
	} {
		_, e := readCompletionStream(context.Background(), strings.NewReader(tc.s+"\n"), nil, func(v string) string { return v })
		if failureClass(e) != tc.want || canRetry(e) != tc.retry || strings.Contains(e.Error(), "private fixture") {
			t.Fatalf("%s: %v", tc.want, e)
		}
	}
}
func TestToolBatchCreatesAndChecksInOneTurn(t *testing.T) {
	s, r, src := taskFixture(1)
	calls := 0
	r.perform(context.Background(), s, "create files", "", func(_ context.Context, _ int, p string, _ func(string)) (string, error) {
		calls++
		if calls == 1 {
			if !strings.Contains(p, "NYRA_TOOLS") || !strings.Contains(p, "Current workspace files") || !strings.Contains(p, "Current task board") {
				t.Error("missing automatic context or batch instructions")
			}
			return `NYRA_TOOLS [{"name":"stage_create","path":"main.go","content":"package main\nfunc main(){}\n"},{"name":"stage_create","path":"go.mod","content":"module fixture\n"},{"name":"check_candidate","path":"main.go"}]`, nil
		}
		if !strings.Contains(p, "Go syntax parsed successfully") || !strings.Contains(p, "main.go") {
			t.Error("missing batch results")
		}
		return "Created and syntax checked", nil
	}, nil, src)
	v := r.snapshot()
	if v.Status != "completed" || calls != 2 || v.ToolActions != 3 || v.Tasks[0].Edits != 2 || v.Tasks[0].Checks != 1 {
		t.Fatalf("unexpected result %+v", v)
	}
}
func TestToolBatchRejectsInvalidAndOversizedAllowance(t *testing.T) {
	for _, raw := range []string{`NYRA_TOOLS [{"name":"stage_write","path":"a.go"}]`, `NYRA_TOOLS [null]`, `NYRA_TOOLS []`, `NYRA_TOOLS [{"name":"read_file","path":"a.go","bogus":true}]`} {
		if _, asked, e := decodeProjectTools(raw); !asked || e == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	s, r, src := taskFixture(1)
	s.ToolCalls = 1
	r.perform(context.Background(), s, "create files", "", func(context.Context, int, string, func(string)) (string, error) {
		return `NYRA_TOOLS [{"name":"stage_create","path":"new.go","content":"package a"},{"name":"check_candidate","path":"new.go"}]`, nil
	}, nil, src)
	v := r.snapshot()
	if v.Status != "failed" || v.EditActions != 0 || v.ToolActions != 0 {
		t.Fatalf("batch partially executed despite allowance %+v", v)
	}
}
func TestToolBatchStopsOnFirstFailure(t *testing.T) {
	s, r, src := taskFixture(1)
	calls := 0
	r.perform(context.Background(), s, "create files", "", func(_ context.Context, _ int, p string, _ func(string)) (string, error) {
		calls++
		if calls == 1 {
			return `NYRA_TOOLS [{"name":"stage_create","path":"b.go","content":"package a"},{"name":"stage_create","path":"new.go","content":"package a"}]`, nil
		}
		if !strings.Contains(p, "Remaining batch operations skipped") {
			t.Error("missing skip result")
		}
		return "BLOCKED: collision", nil
	}, nil, src)
	v := r.snapshot()
	if v.EditActions != 0 || v.ToolActions != 1 {
		t.Fatalf("batch continued after failure %+v", v)
	}
}
func TestProviderFailoverKeepsLogicalAgentAndCandidate(t *testing.T) {
	s, r, src := taskFixture(2)
	s.ContinueOnWorkerFailure = true
	s.Agents[0].lane = "codex://local"
	s.Agents[1].lane = "local"
	s.Agents[1].ProviderID = strings.Repeat("b", 32)
	r.run.Agents[1].ProviderID = s.Agents[1].ProviderID
	r.run.Agents[1].Provider = "Local fixture"
	r.run.Agents[1].Model = "local-model"
	calls := 0
	r.perform(context.Background(), s, "create files", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
		calls++
		if i != 0 {
			t.Errorf("identity changed to %d", i)
		}
		switch calls {
		case 1:
			return `NYRA_TOOL {"name":"stage_create","path":"new.go","content":"package a"}`, nil
		case 2:
			return "", &providerFailure{"provider_quota", "quota reached"}
		case 3:
			if r.snapshot().Agents[0].ProviderID != s.Agents[1].ProviderID || !strings.Contains(p, "new.go") {
				t.Error("fallback lost provider or candidate")
			}
			return `NYRA_TOOL {"name":"check_candidate","path":"new.go"}`, nil
		default:
			return "Finished with actual syntax check", nil
		}
	}, nil, src)
	v := r.snapshot()
	if v.Status != "completed" || calls != 4 || len(v.Tasks) != 1 || v.Tasks[0].Agent != 0 || v.Tasks[0].Edits != 1 || v.Tasks[0].Checks != 1 || !v.Agents[0].IsLead || v.Agents[1].Calls != 0 {
		t.Fatalf("unexpected fallback %+v", v)
	}
	if r.taskState.Roster[0].ProviderID != s.Agents[1].ProviderID || r.taskState.Spec.Agents[0].ProviderID == s.Agents[1].ProviderID {
		t.Fatal("checkpoint approval or fallback roster incorrect")
	}
}
func TestUnavailableLeadWithoutFallbackDoesNotRepeatCalls(t *testing.T) {
	s, r, src := taskFixture(1)
	s.ContinueOnWorkerFailure = true
	s.Agents[0].lane = "codex://local"
	calls := 0
	r.perform(context.Background(), s, "create files", "", func(context.Context, int, string, func(string)) (string, error) {
		calls++
		return "", &providerFailure{"cli_interrupted", "interrupted"}
	}, nil, src)
	v := r.snapshot()
	if calls != 1 || len(v.Tasks) != 1 || v.Status != "failed" {
		t.Fatalf("unavailable provider retried %+v", v)
	}
}

func TestPausedCodexLaneDoesNotCallSecondCodexLead(t *testing.T) {
	s, r, src := taskFixture(2)
	s.LeadCount = 2
	s.ContinueOnWorkerFailure = true
	s.Agents[0].lane = "codex://local"
	s.Agents[1].lane = "codex://local"
	calls := 0
	r.perform(context.Background(), s, "create files", "", func(context.Context, int, string, func(string)) (string, error) {
		calls++
		return "", &providerFailure{"provider_quota", "quota reached"}
	}, nil, src)
	v := r.snapshot()
	if calls != 1 || v.Agents[1].Calls != 0 || v.Status != "failed" {
		t.Fatalf("quota was retried through another Codex profile %+v", v)
	}
}
func TestProviderFailoverDisabledDoesNotSwitch(t *testing.T) {
	s, r, src := taskFixture(2)
	s.ContinueOnWorkerFailure = false
	s.Agents[0].lane = "codex://local"
	s.Agents[1].lane = "local"
	calls := 0
	r.perform(context.Background(), s, "create files", "", func(context.Context, int, string, func(string)) (string, error) {
		calls++
		return "", &providerFailure{"cli_interrupted", "interrupted"}
	}, nil, src)
	v := r.snapshot()
	if calls != 1 || v.Status != "failed" || v.Agents[1].Calls != 0 {
		t.Fatalf("fallback used without opt-in %+v", v)
	}
}
