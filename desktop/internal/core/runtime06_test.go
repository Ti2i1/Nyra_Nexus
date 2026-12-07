package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCoLeadsIndependentAndDeduplicatedDispatch(t *testing.T) {
	s := sampleTeam()
	s.LeadCount = 2
	s.Parallelism = 4
	s.Adaptive = true
	for i := range s.Agents {
		s.Agents[i].lane = fmt.Sprintf("provider-%d", i)
	}
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	var entered atomic.Int32
	var calls [5]atomic.Int32
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	r.perform(ctx, s, "goal", "", func(ctx context.Context, i int, p string, _ func(string)) (string, error) {
		n := calls[i].Add(1)
		if i < 2 && n == 1 {
			entered.Add(1)
			for entered.Load() < 2 && ctx.Err() == nil {
				time.Sleep(time.Millisecond)
			}
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			if i == 0 {
				return "WORKERS: 2\nCORE_PLAN", nil
			}
			return "WORKERS: 2,3\nUI_PLAN", nil
		}
		if i == 0 {
			if !strings.Contains(p, "UI_PLAN") || !strings.Contains(p, "RESULT_3") {
				t.Error("integration did not receive co-lead result")
			}
			return "final", nil
		}
		if i == 1 || i == 4 {
			t.Error("unexpected worker invocation")
		}
		if !strings.Contains(p, "CORE_PLAN") || !strings.Contains(p, "UI_PLAN") {
			t.Error("missing lead context")
		}
		if i == 3 && !strings.Contains(p, "assigned task from lead Agent 1") {
			t.Error("wrong worker owner")
		}
		return fmt.Sprintf("ROLE: Reviewer\nRESULT_%d", i), nil
	}, nil)
	v := r.snapshot()
	if v.Status != "completed" || v.Calls != 5 || v.PeakCalls < 2 || calls[2].Load() != 1 || v.Agents[4].Status != "idle" || !v.Agents[1].IsLead {
		t.Fatalf("unexpected: %+v", v)
	}
}
func TestCoLeadsNoWorkersAndInvalidSelection(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		s := sampleTeam()
		s.LeadCount = 2
		s.Adaptive = true
		s.Parallelism = 2
		r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
		var first atomic.Int32
		r.perform(context.Background(), s, "goal", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
			if i >= 2 {
				t.Error("unused worker called")
			}
			if strings.Contains(p, "Review the actual team contributions") {
				return "integrated", nil
			}
			first.Add(1)
			if invalid && i == 1 {
				return "WORKERS: 1\nwrong", nil
			}
			return "WORKERS: none\nresult", nil
		}, nil)
		v := r.snapshot()
		if invalid {
			if v.Status != "failed" || v.Calls != 2 {
				t.Fatal(v.Status, v.Calls)
			}
		} else if v.Status != "completed" || v.Calls != 3 || v.Agents[4].Status != "idle" || v.Report != "integrated" {
			t.Fatal(v.Status, v.Calls, v.Report)
		}
	}
}
func TestStagedWorkFreshReadConflictAndExport(t *testing.T) {
	src := &projectTools{files: map[string]string{"a.go": "package a\nconst Value=1\n"}}
	w := newStagedWork(src)
	edit := projectToolRequest{Name: "stage_replace", Path: "a.go", Old: "Value=1", New: "Value=2"}
	if _, _, _, e := w.call(1, edit); e == nil {
		t.Fatal("write without read accepted")
	}
	for i := 1; i <= 2; i++ {
		if _, read, _, e := w.call(i, projectToolRequest{Name: "read_file", Path: "a.go"}); e != nil || !read {
			t.Fatal(e)
		}
	}
	var ok atomic.Int32
	var wg sync.WaitGroup
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, _, edited, e := w.call(i, edit); e == nil && edited {
				ok.Add(1)
			}
		}(i)
	}
	wg.Wait()
	if ok.Load() != 1 || src.files["a.go"] != "package a\nconst Value=1\n" {
		t.Fatal("source changed or conflicting edits accepted")
	}
	if _, _, _, e := w.call(2, projectToolRequest{Name: "stage_create", Path: "../bad.go", Content: "package bad"}); e == nil {
		t.Fatal("unsafe path accepted")
	}
	if _, _, _, e := w.call(2, projectToolRequest{Name: "stage_create", Path: "A.go", Content: "package a"}); e == nil {
		t.Fatal("case collision accepted")
	}
	if _, _, edited, e := w.call(2, projectToolRequest{Name: "stage_create", Path: "b.json", Content: `{"ok":true}`}); e != nil || !edited {
		t.Fatal(e)
	}
	report, n, e := w.report()
	if e != nil || n != 2 {
		t.Fatal(report, n, e)
	}
	p, e := parseProposal(report)
	if e != nil || p.Files[0].Content != "package a\nconst Value=2\n" || !strings.Contains(p.Summary, "base SHA-256") {
		t.Fatal(p, e)
	}
	passed, failed, skipped, _ := w.checks()
	if passed != 2 || failed != 0 || skipped != 0 {
		t.Fatal(passed, failed, skipped)
	}
}
func TestStagedRunOnlyExportsRealToolProducedCandidate(t *testing.T) {
	s := sampleTeam()
	s.Agents = s.Agents[:2]
	s.Adaptive = true
	s.StageEdits = true
	s.RequireEvidence = true
	s.ToolCalls = 4
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 2)}}
	calls := 0
	src := &projectTools{files: map[string]string{"main.go": "package main\nconst Count=1\n"}}
	r.perform(context.Background(), s, "increment count", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
		if i == 0 {
			if strings.Contains(p, "Review the actual team contributions") {
				return `{"summary":"fabricated","files":[{"path":"invented.go","content":"wrong"}]}`, nil
			}
			return "WORKERS: 1\nChange Count", nil
		}
		calls++
		switch calls {
		case 1:
			return `NYRA_TOOL {"name":"read_file","path":"main.go"}`, nil
		case 2:
			if !strings.Contains(p, "Count=1") {
				t.Error("no actual source")
			}
			return `NYRA_TOOL {"name":"stage_replace","path":"main.go","old":"Count=1","new":"Count=2"}`, nil
		case 3:
			return `NYRA_TOOL {"name":"check_candidate","path":"main.go"}`, nil
		default:
			return "ROLE: Engineer\nChanged count. No tests run.", nil
		}
	}, nil, src)
	v := r.snapshot()
	p, e := parseProposal(v.Report)
	if v.Status != "completed" || e != nil || len(p.Files) != 1 || p.Files[0].Path != "main.go" || !strings.Contains(p.Files[0].Content, "Count=2") || v.ReadActions != 1 || v.EditActions != 1 || v.StaticPassed != 1 || v.StagedFiles != 1 || v.ToolActions != 3 {
		t.Fatalf("%s %v %+v", v.Status, e, v)
	}
}
func TestStagedRunRejectsNoEvidenceAndInvalidSyntax(t *testing.T) {
	for _, badSyntax := range []bool{false, true} {
		s := sampleTeam()
		s.Agents = s.Agents[:2]
		s.StageEdits = true
		s.RequireEvidence = true
		s.ToolCalls = 3
		r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 2)}}
		n := 0
		r.perform(context.Background(), s, "goal", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
			if i == 0 {
				return "plan or synthesis", nil
			}
			n++
			if !badSyntax {
				return "I fixed everything, tests passed", nil
			}
			if n == 1 {
				return `NYRA_TOOL {"name":"read_file","path":"a.go"}`, nil
			}
			if n == 2 {
				return `NYRA_TOOL {"name":"stage_replace","path":"a.go","old":"package a","new":"not Go"}`, nil
			}
			return "candidate edited", nil
		}, nil, &projectTools{files: map[string]string{"a.go": "package a\n"}})
		v := r.snapshot()
		if v.Status != "failed" || v.Report != "" {
			t.Fatal(v.Status, v.Report)
		}
		if badSyntax && v.StaticFailed != 1 {
			t.Fatal(v)
		}
	}
}

func TestAutomaticContextUsesCurrentCandidate(t *testing.T) {
	w := newStagedWork(&projectTools{files: map[string]string{"src/metrics.go": "package metrics\nconst Limit=1\n", "README.md": "Project overview", "a.txt": "unrelated"}})
	text, n := w.contextFor("Change metrics Limit")
	if n != 3 || !strings.Contains(text, "Limit=1") || !strings.Contains(text, "src/metrics.go") {
		t.Fatal(text, n)
	}
	if _, _, _, e := w.call(1, projectToolRequest{Name: "stage_replace", Path: "src/metrics.go", Old: "Limit=1", New: "Limit=2"}); e == nil {
		t.Fatal("automatic excerpts incorrectly counted as edit receipts")
	}
	if _, _, _, e := w.call(1, projectToolRequest{Name: "read_file", Path: "src/metrics.go"}); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e := w.call(1, projectToolRequest{Name: "stage_replace", Path: "src/metrics.go", Old: "Limit=1", New: "Limit=2"}); e != nil {
		t.Fatal(e)
	}
	text, _ = w.contextFor("Change metrics Limit")
	if !strings.Contains(text, "Limit=2") || strings.Contains(text, "Limit=1") {
		t.Fatal(text)
	}
}

func TestMaterializeCandidateDoesNotTouchOriginal(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "main.go")
	if e := os.WriteFile(original, []byte("package old\n"), 0600); e != nil {
		t.Fatal(e)
	}
	p := Proposal{Summary: "candidate", Files: []ProposedFile{{Path: "main.go", Content: "package updated\n"}, {Path: "sub/config.json", Content: `{"ok":true}`}}}
	folder, e := materializeCandidate(root, p)
	if e != nil {
		t.Fatal(e)
	}
	if folder == root {
		t.Fatal("original was used as candidate")
	}
	before, _ := os.ReadFile(original)
	after, _ := os.ReadFile(filepath.Join(folder, "main.go"))
	if string(before) != "package old\n" || string(after) != "package updated\n" {
		t.Fatal(string(before), string(after))
	}
	if _, e = materializeCandidate(root, Proposal{Summary: "unsafe", Files: []ProposedFile{{Path: "../main.go", Content: "unsafe"}}}); e == nil {
		t.Fatal("unsafe export accepted")
	}
}

func TestCoLeadsCanBothEditWithoutWorkers(t *testing.T) {
	s := sampleTeam()
	s.LeadCount = 2
	s.Agents = s.Agents[:3]
	s.Adaptive = true
	s.StageEdits = true
	s.RequireEvidence = true
	s.ToolCalls = 3
	s.Parallelism = 2
	for i := range s.Agents {
		s.Agents[i].lane = fmt.Sprintf("provider-%d", i)
	}
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 3)}}
	var calls [3]atomic.Int32
	src := &projectTools{files: map[string]string{"a.go": "package a\nconst X=1\n", "b.go": "package b\nconst X=1\n"}}
	r.perform(context.Background(), s, "change X in both files", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
		if i >= 2 {
			t.Error("unused worker invoked")
			return "", fmt.Errorf("worker invoked")
		}
		if strings.Contains(p, "Review the actual team contributions") {
			return "integrated; no tests run", nil
		}
		path := []string{"a.go", "b.go"}[i]
		switch calls[i].Add(1) {
		case 1:
			return fmt.Sprintf(`NYRA_TOOL {"name":"read_file","path":%q}`, path), nil
		case 2:
			return fmt.Sprintf(`NYRA_TOOL {"name":"stage_replace","path":%q,"old":"X=1","new":"X=2"}`, path), nil
		default:
			return "WORKERS: none\nChanged my file", nil
		}
	}, nil, src)
	v := r.snapshot()
	p, e := parseProposal(v.Report)
	if v.Status != "completed" || e != nil || len(p.Files) != 2 || v.EditActions != 2 || v.ReadActions != 2 || v.StaticPassed != 2 || v.AutoContextReads < 2 || v.Agents[2].Status != "idle" {
		t.Fatalf("status=%s error=%v counts=%d/%d/%d", v.Status, e, v.EditActions, v.ReadActions, v.AutoContextReads)
	}
}
