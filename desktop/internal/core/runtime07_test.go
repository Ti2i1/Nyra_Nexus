package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nyra-nexus/desktop/internal/wire"
)

func taskFixture(n int) (TeamSpec, *teamRuntime, *projectTools) {
	s := sampleTeam()
	s.Agents = s.Agents[:n]
	s.StageEdits = true
	s.RequireEvidence = true
	s.TaskMode = true
	s.TaskLimit = 8
	s.ToolCalls = 6
	s.Parallelism = 3
	s.LocalSlots = 1
	s.Retries = 0
	views := make([]AgentView, n)
	for i := range s.Agents {
		s.Agents[i].lane = fmt.Sprintf("provider-%d", i)
		views[i] = AgentView{Name: s.Agents[i].Name, ProviderID: s.Agents[i].ProviderID, Provider: "fixture", Role: "Auto"}
	}
	r := &teamRuntime{run: TeamRun{Status: "running", Agents: views}}
	src := &projectTools{files: map[string]string{"a.go": "package a\nconst X=1\n", "b.go": "package b\nconst Y=1\n"}}
	return s, r, src
}
func TestTaskEngineDynamicWorkerAndEvidence(t *testing.T) {
	s, r, src := taskFixture(2)
	var root, work, verify atomic.Int32
	r.perform(context.Background(), s, "Change X safely", "", func(ctx context.Context, i int, p string, _ func(string)) (string, error) {
		switch currentTask(ctx) {
		case 1:
			switch root.Add(1) {
			case 1:
				return `NYRA_TOOL {"name":"spawn_worker","agent":1,"label":"Specialist"}`, nil
			case 2:
				return `NYRA_TOOL {"name":"delegate_task","agent":2,"mode":"edit","task":"Change X in a.go","acceptance":"X=2","dependsOn":[1]}`, nil
			default:
				return "Delegated concrete edit", nil
			}
		case 2:
			if i != 2 || !strings.Contains(p, "Full automatically read approved candidate file a.go") {
				t.Errorf("unexpected worker/context %d", i)
			}
			switch work.Add(1) {
			case 1:
				return `NYRA_TOOL {"name":"stage_replace","path":"a.go","old":"X=1","new":"X=2"}`, nil
			case 2:
				return `NYRA_TOOL {"name":"delegate_task","agent":0,"mode":"verify","task":"Check syntax of a.go","acceptance":"actual parser success","dependsOn":[2]}`, nil
			default:
				return "ROLE: Developer\nEdited X", nil
			}
		case 3:
			if i != 0 || !strings.Contains(p, "Dependency #2: edited") {
				t.Errorf("dependency not delivered: %d", i)
			}
			switch verify.Add(1) {
			case 1:
				return `NYRA_TOOL {"name":"check_candidate","path":"a.go"}`, nil
			case 2:
				return `NYRA_TOOL {"name":"retire_worker","agent":2}`, nil
			default:
				return "Parser checked; no runtime tests", nil
			}
		default:
			return "", fmt.Errorf("unexpected task %d", currentTask(ctx))
		}
	}, nil, src)
	v := r.snapshot()
	p, e := parseProposal(v.Report)
	if e != nil || v.Status != "completed" || len(v.Tasks) != 3 || v.Tasks[0].Status != "planned" || v.Tasks[1].Status != "edited" || v.Tasks[2].Status != "checked" || v.Agents[1].Calls != 0 || v.Agents[2].Status != "retired" || v.Tasks[1].Reads < 1 || v.Tasks[1].Edits != 1 || v.Tasks[2].Checks != 1 || p.Files[0].Content != "package a\nconst X=2\n" || src.files["a.go"] != "package a\nconst X=1\n" {
		t.Fatalf("unexpected result %s err=%v run=%+v", v.Status, e, v)
	}
}
func TestTaskEngineDispatchesWhileLeadStillWorking(t *testing.T) {
	s, r, src := taskFixture(2)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var root, worker atomic.Int32
	entered := make(chan struct{})
	leadEntered := make(chan struct{})
	r.perform(ctx, s, "goal", "", func(c context.Context, i int, p string, _ func(string)) (string, error) {
		if i == 0 {
			if root.Add(1) == 1 {
				return `NYRA_TOOL {"name":"delegate_task","agent":1,"mode":"edit","task":"Change X in a.go","acceptance":"X=2","dependsOn":[]}`, nil
			}
			close(leadEntered)
			select {
			case <-entered:
				return "delegated", nil
			case <-c.Done():
				return "", c.Err()
			}
		}
		if worker.Add(1) == 1 {
			select {
			case <-leadEntered:
			case <-c.Done():
				return "", c.Err()
			}
			close(entered)
			return `NYRA_TOOL {"name":"stage_replace","path":"a.go","old":"X=1","new":"X=2"}`, nil
		}
		return "Edited", nil
	}, nil, src)
	v := r.snapshot()
	if v.Status != "completed" || v.PeakCalls < 2 || v.Tasks[1].Status != "edited" {
		t.Fatalf("no overlapping ready work: %+v", v)
	}
}
func TestTaskEngineBlocksFabricatedSuccessAndDependents(t *testing.T) {
	s, r, src := taskFixture(3)
	var root atomic.Int32
	r.perform(context.Background(), s, "goal", "", func(c context.Context, i int, p string, _ func(string)) (string, error) {
		if i == 0 {
			switch root.Add(1) {
			case 1:
				return `NYRA_TOOL {"name":"delegate_task","agent":1,"mode":"edit","task":"Edit a.go","acceptance":"X=2","dependsOn":[1]}`, nil
			case 2:
				return `NYRA_TOOL {"name":"delegate_task","agent":2,"mode":"verify","task":"Review a.go","acceptance":"parser success","dependsOn":[2]}`, nil
			default:
				return "Plan complete", nil
			}
		}
		if i == 2 {
			t.Error("dependent ran despite missing edit")
		}
		return "All tests passed and files changed", nil
	}, nil, src)
	v := r.snapshot()
	if v.Status != "failed" || len(v.Tasks) != 3 || v.Tasks[1].Status != "blocked" || v.Tasks[2].Status != "blocked" || v.Agents[2].Calls != 0 || v.Report != "" {
		t.Fatalf("fabricated completion accepted: %+v", v)
	}
}
func TestTaskEngineRepairsActualParseFailure(t *testing.T) {
	s, r, src := taskFixture(1)
	var first, repair atomic.Int32
	r.perform(context.Background(), s, "Change a.go", "", func(c context.Context, i int, p string, _ func(string)) (string, error) {
		if currentTask(c) == 1 {
			if first.Add(1) == 1 {
				return `NYRA_TOOL {"name":"stage_replace","path":"a.go","old":"package a","new":"not Go"}`, nil
			}
			return "Edited", nil
		}
		if !strings.Contains(p, "Repair candidate syntax errors reported by the core") {
			t.Error("missing parser evidence")
		}
		switch repair.Add(1) {
		case 1:
			return `NYRA_TOOL {"name":"read_file","path":"a.go"}`, nil
		case 2:
			return `NYRA_TOOL {"name":"stage_replace","path":"a.go","old":"not Go\nconst X=1","new":"package a\nconst X=2"}`, nil
		default:
			return "Corrected candidate", nil
		}
	}, nil, src)
	v := r.snapshot()
	if v.Status != "completed" || len(v.Tasks) != 2 || v.StaticPassed != 1 || v.StaticFailed != 0 {
		t.Fatalf("repair failed: %+v", v)
	}
}
func TestTaskEngineResumeKeepsCandidateAndBudget(t *testing.T) {
	s, r, src := taskFixture(2)
	ctx, cancel := context.WithCancel(context.Background())
	var n, worker atomic.Int32
	r.perform(ctx, s, "goal", "", func(c context.Context, i int, p string, _ func(string)) (string, error) {
		if i == 0 {
			if n.Add(1) == 1 {
				return `NYRA_TOOL {"name":"delegate_task","agent":1,"mode":"edit","task":"Change X in a.go","acceptance":"X=2","dependsOn":[1]}`, nil
			}
			return "delegated", nil
		}
		if worker.Add(1) == 1 {
			return `NYRA_TOOL {"name":"stage_replace","path":"a.go","old":"X=1","new":"X=2"}`, nil
		}
		cancel()
		return "", context.Canceled
	}, nil, src)
	before := r.snapshot()
	cp := copyCheckpoint(r.taskState)
	if before.Status != "cancelled" || len(cp.Draft) != 1 || before.Tasks[0].Status != "planned" || before.Tasks[1].Status != "cancelled" || before.Report == "" {
		t.Fatalf("no recoverable draft: %+v %+v", before, cp)
	}
	before.Status = "running"
	before.ActiveCalls = 0
	before.Error = ""
	r2 := &teamRuntime{run: before, taskState: cp}
	r2.perform(context.Background(), s, "goal", "", func(c context.Context, i int, p string, _ func(string)) (string, error) {
		if i != 1 || currentTask(c) != 2 || !strings.Contains(p, "const X=2") {
			t.Errorf("resume lost state or replayed completed task")
		}
		return "Prior edit retained, done", nil
	}, nil, src)
	after := r2.snapshot()
	if after.Status != "completed" || after.Calls != before.Calls+1 || after.Tasks[0].Calls != before.Tasks[0].Calls || after.Tasks[1].Edits != 1 {
		t.Fatalf("resume invalid: %+v", after)
	}
}
func TestTaskEngineRejectsToolBudgetAndInvalidDependencies(t *testing.T) {
	s, r, src := taskFixture(2)
	s.TaskLimit = 2
	var n atomic.Int32
	r.perform(context.Background(), s, "goal", "", func(c context.Context, i int, p string, _ func(string)) (string, error) {
		switch n.Add(1) {
		case 1:
			return `NYRA_TOOL {"name":"delegate_task","agent":7,"mode":"edit","task":"x","acceptance":"y","dependsOn":[]}`, nil
		case 2:
			if !strings.Contains(p, "Tool error:") {
				t.Error("unapproved agent not rejected")
			}
			return `NYRA_TOOL {"name":"delegate_task","agent":1,"mode":"edit","task":"x","acceptance":"y","dependsOn":[2]}`, nil
		case 3:
			if !strings.Contains(p, "dependencies must be distinct existing task IDs") {
				t.Error("future dependency accepted")
			}
			return `NYRA_TOOL {"name":"retire_worker","agent":0}`, nil
		default:
			if !strings.Contains(p, "existing non-lead worker number") {
				t.Error("lead retirement accepted")
			}
			return "No actual work", nil
		}
	}, nil, src)
	v := r.snapshot()
	if v.Status != "failed" || len(v.Tasks) != 1 || v.Tasks[0].Delegations != 0 || v.Tasks[0].Status != "blocked" {
		t.Fatal(v)
	}
}
func TestTaskCheckpointHashAndPathCollisions(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"a.go": "package a\n", "unapproved.go": "package a\n"} {
		if e := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); e != nil {
			t.Fatal(e)
		}
	}
	src, e := snapshotProjectFiles(root, []string{"a.go"})
	if e != nil {
		t.Fatal(e)
	}
	w := newStagedWork(src)
	if _, _, _, e = w.call(0, projectToolRequest{Name: "stage_create", Path: "unapproved.go", Content: "package a"}); e == nil {
		t.Fatal("overlapping unapproved path allowed")
	}
	if e = w.restoreChanges(map[string]string{"unapproved.go": "package changed"}); e == nil {
		t.Fatal("checkpoint collides with existing original")
	}
	if sourceFingerprint(src) == sourceFingerprint(&projectTools{files: map[string]string{"a.go": "changed"}}) {
		t.Fatal("hash did not bind content")
	}
	if d := candidateDiff("a.go", "package a\nconst X=1\n", "package a\nconst X=2\n"); !strings.Contains(d, "- const X=1") || !strings.Contains(d, "+ const X=2") || !strings.Contains(d, "SHA-256") {
		t.Fatal(d)
	}
}
func TestTaskBoardFrameBudgetAndCheckpointCopy(t *testing.T) {
	v := TeamRun{Agents: make([]AgentView, 8), Tasks: make([]TaskRecord, 16), Events: make([]TeamEvent, 80), Report: strings.Repeat(`\u003c`, 3900)}
	for i := range v.Agents {
		v.Agents[i].Output = strings.Repeat("<", 4500)
	}
	for i := range v.Tasks {
		v.Tasks[i] = TaskRecord{ID: i + 1, Objective: strings.Repeat("<", 800), Acceptance: strings.Repeat("<", 240), Result: strings.Repeat("<", 320), Error: strings.Repeat("<", 160)}
	}
	for i := range v.Events {
		v.Events[i].Text = strings.Repeat("<", 160)
	}
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	var out strings.Builder
	if e = wire.Write(&out, wire.Response{Version: wire.Version, ID: 1, Result: b}); e != nil {
		t.Fatalf("IPC bound exceeded: %d: %v", len(b), e)
	}
	cp := &TaskCheckpoint{Draft: map[string]string{"a.go": "abc"}, Roster: []AgentSpec{{Name: "a"}}}
	c := copyCheckpoint(cp)
	c.Draft["a.go"] = "bad"
	c.Roster[0].Name = "b"
	if cp.Draft["a.go"] != "abc" || cp.Roster[0].Name != "a" {
		t.Fatal("checkpoint aliases mutable state")
	}
}
