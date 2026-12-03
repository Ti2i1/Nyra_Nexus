package core

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"nyra-nexus/desktop/internal/wire"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkspaceEmptyAndAutomaticTextSelection(t *testing.T) {
	root := t.TempDir()
	w, limited, err := snapshotWorkspace(root)
	if err != nil || limited || w == nil || len(w.files) != 0 || w.root != root {
		t.Fatalf("empty: %+v %v %v", w, limited, err)
	}
	for name, text := range map[string]string{"README.txt": "spec", "main.go": "package main", ".env": "private", "credentials.txt": "private", "binary.txt": "\x00binary"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.Symlink(filepath.Join(root, "README.txt"), filepath.Join(root, "link.txt"))
	w, limited, err = snapshotWorkspace(root)
	if err != nil || !limited || len(w.files) != 2 || w.files["README.txt"] != "spec" || w.files["main.go"] != "package main" {
		t.Fatalf("unexpected scope: %+v %v %v", w, limited, err)
	}
}

func TestGreenfieldBrokerCreatesActualFilesWithoutWorker(t *testing.T) {
	s, r, _ := taskFixture(2)
	s.RequireEvidence = false
	s.ToolCalls = 5
	if err := validateTeam(s); err != nil {
		t.Fatal(err)
	}
	src, err := emptyProjectSnapshot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var calls int
	goal := strings.Repeat("x", 900) + " FULL_GOAL_MARKER create main.go"
	r.perform(context.Background(), s, goal, "", func(_ context.Context, i int, prompt string, _ func(string)) (string, error) {
		if i != 0 {
			t.Fatal("unnecessary worker called")
		}
		p := codexBrokerPrompt(prompt)
		if !strings.Contains(p, "You are NOT restricted to read-only Nyra tools") || strings.Contains(p, "Text-only planning and review") || !strings.Contains(p, "stage_write") || !strings.Contains(p, "FULL_GOAL_MARKER") {
			t.Error("broker instructions missing or contradictory")
		}
		calls++
		switch calls {
		case 1:
			return "```json\nNYRA_TOOL {\"name\":\"list_files\"}\n```", nil
		case 2:
			if !strings.Contains(prompt, "[]") {
				t.Error("empty result missing")
			}
			return `NYRA_TOOL {"name":"stage_write","path":"go.mod","content":"module nyranet\n\ngo 1.23\n"}`, nil
		case 3:
			return `NYRA_TOOL {"name":"stage_write","path":"main.go","content":"package main\nfunc main(){}\n"}`, nil
		case 4:
			return `NYRA_TOOL {"name":"check_candidate","path":"main.go"}`, nil
		default:
			return "Created files and checked Go syntax; no runtime test.", nil
		}
	}, nil, src)
	v := r.snapshot()
	if v.Status != "completed" || v.StagedFiles != 2 || v.EditActions != 2 || v.StaticPassed != 1 || v.Agents[1].Calls != 0 {
		t.Fatalf("greenfield failed %+v", v)
	}
	p, e := parseStagedProposal(v.Report)
	if e != nil {
		t.Fatal(e)
	}
	dest, e := materializeCandidate(t.TempDir(), p)
	if e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(filepath.Join(dest, "main.go")); e != nil || string(b) != "package main\nfunc main(){}\n" {
		t.Fatal(string(b), e)
	}
	if _, e := os.Stat(filepath.Join(src.root, "main.go")); !os.IsNotExist(e) {
		t.Fatal("original project modified")
	}
}

func TestStageWriteConflictEmptyAndLargerCandidate(t *testing.T) {
	for _, raw := range []string{`NYRA_TOOL {"name":"stage_write","path":"a.go"}`, `NYRA_TOOL {"name":"stage_write","path":"a.go","content":null}`} {
		if _, _, e := decodeProjectTool(raw); e == nil {
			t.Fatal("implicit empty file accepted")
		}
	}
	w := newStagedWork(&projectTools{files: map[string]string{"a.go": "package a\n"}})
	edit := projectToolRequest{Name: "stage_write", Path: "a.go", Content: "package a\nconst X=1\n"}
	if _, _, _, e := w.call(0, edit); e == nil {
		t.Fatal("write without revision")
	}
	for i := 0; i < 2; i++ {
		if _, _, _, e := w.call(i, projectToolRequest{Name: "read_file", Path: "a.go"}); e != nil {
			t.Fatal(e)
		}
	}
	if _, _, _, e := w.call(0, edit); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e := w.call(1, edit); e == nil {
		t.Fatal("stale full write")
	}
	for i := 0; i < 12; i++ {
		path := string(rune('b'+i)) + ".txt"
		if _, _, _, e := w.call(0, projectToolRequest{Name: "stage_write", Path: path, Content: strings.Repeat("text\n", 2000)}); e != nil {
			t.Fatal(e)
		}
	}
	if _, _, _, e := w.call(0, projectToolRequest{Name: "stage_write", Path: "empty.txt", Content: ""}); e != nil {
		t.Fatal(e)
	}
	report, n, e := w.report()
	if e != nil || n != 14 || len(report) <= 20*1024 {
		t.Fatal(n, e)
	}
	p, e := parseStagedProposal(report)
	if e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	if e = wire.Write(&buf, TeamRun{Report: report}); e != nil {
		t.Fatal(e)
	}
	var v TeamRun
	if e = wire.NewReader(&buf).Read(&v); e != nil || v.Report != report {
		t.Fatal(e)
	}
	if _, e = materializeCandidate(t.TempDir(), p); e != nil {
		t.Fatal(e)
	}
}

func TestLeadReviewsBlockedTaskAndRetries(t *testing.T) {
	s, r, src := taskFixture(2)
	s.ContinueOnWorkerFailure = true
	var lead, worker, review atomic.Int32
	r.perform(context.Background(), s, "Fix actual code", "", func(ctx context.Context, i int, p string, _ func(string)) (string, error) {
		switch currentTask(ctx) {
		case 1:
			if lead.Add(1) == 1 {
				return `NYRA_TOOL {"name":"delegate_task","agent":1,"mode":"edit","task":"Change a.go","acceptance":"X=2","dependsOn":[1]}`, nil
			}
			return "Delegated", nil
		case 2:
			switch worker.Add(1) {
			case 1:
				return "BLOCKED: temporary uncertainty", nil
			case 2:
				return `NYRA_TOOL {"name":"stage_replace","path":"a.go","old":"X=1","new":"X=2"}`, nil
			default:
				return "Edited", nil
			}
		case 3:
			if !strings.Contains(p, "Review blocked assignments") {
				t.Error("missing recovery objective")
			}
			if review.Add(1) == 1 {
				return `NYRA_TOOL {"name":"retry_task","targetTask":2}`, nil
			}
			return "Retried the blocked worker", nil
		default:
			t.Errorf("unexpected task %d", currentTask(ctx))
			return "BLOCKED: unexpected", nil
		}
	}, nil, src)
	v := r.snapshot()
	if v.Status != "completed" || len(v.Tasks) != 3 || v.Tasks[1].Status != "edited" || v.Tasks[2].Supervision != 1 || v.Tasks[1].Calls != 3 {
		t.Fatalf("recovery failed %+v", v)
	}
}

func TestLeadWithdrawsWithoutFakingDependencyEvidence(t *testing.T) {
	s, r, _ := taskFixture(2)
	q := &taskQueue{r: r, spec: &s, leaders: 1}
	if e := q.init("goal"); e != nil {
		t.Fatal(e)
	}
	r.run.Tasks[0].Status = "running"
	r.run.Tasks = append(r.run.Tasks, TaskRecord{ID: 2, Agent: 1, Creator: 0, Kind: "edit", Status: "blocked"})
	ctx := context.WithValue(context.Background(), taskIDKey{}, 1)
	if _, e := q.tool(ctx, 0, projectToolRequest{Name: "withdraw_task", TargetTask: 2}); e != nil {
		t.Fatal(e)
	}
	if taskDone(r.run.Tasks[1].Status) || !taskResolved(r.run.Tasks[1].Status) || r.run.Tasks[0].Supervision != 1 {
		t.Fatal("withdrawal treated as evidence")
	}
	if e := q.init("goal"); e != nil || r.run.Tasks[1].Status != "withdrawn" {
		t.Fatal("withdrawn task reactivated", e)
	}
}

func TestUnchangedProviderHealthDoesNotFloodDebug(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"fixture"}]}`))
	}))
	defer srv.Close()
	p := Provider{ID: strings.Repeat("b", 32), Endpoint: srv.URL + "/v1", Model: "fixture", Enabled: true}
	var mon providerMonitor
	var log debugLog
	for i := 0; i < 3; i++ {
		mon.inspect(p, "", true, &log)
		deadline := time.Now().Add(time.Second)
		for {
			mon.mu.Lock()
			v := mon.items[p.ID]
			done := !v.probing
			if done {
				v.next = time.Time{}
			}
			mon.mu.Unlock()
			if done {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("probe timed out")
			}
			time.Sleep(time.Millisecond)
		}
	}
	if len(log.snapshot()) != 1 {
		b, _ := json.Marshal(log.snapshot())
		t.Fatal(string(b))
	}
}

func TestContainerCommandPlanAndArchive(t *testing.T) {
	d := dockerWorkspace{image: "sha256:" + strings.Repeat("a", 64)}
	command := "go test ./... && echo done"
	args := d.runArgs("nyra-workspace-test", command)
	joined := strings.Join(args, " ")
	for _, flag := range []string{"--network none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--user 10000:10000", "--pull=never", "--entrypoint /bin/sh"} {
		if !strings.Contains(joined, flag) {
			t.Fatal(flag)
		}
	}
	if args[len(args)-1] != command || strings.Contains(joined, "--privileged") || strings.Contains(joined, "--mount") || strings.Contains(joined, "--volume") {
		t.Fatal(args)
	}
	d.network = true
	if !strings.Contains(strings.Join(d.runArgs("nyra-workspace-test", command), " "), "--network bridge") {
		t.Fatal("network opt-in missing")
	}
	b, e := workspaceArchive(map[string]string{"src/main.go": "package main\n"})
	if e != nil {
		t.Fatal(e)
	}
	tr := tar.NewReader(bytes.NewReader(b))
	h, e := tr.Next()
	if e != nil || h.Name != "src/main.go" || h.Typeflag != tar.TypeReg {
		t.Fatal(h, e)
	}
	content, e := io.ReadAll(tr)
	if e != nil || string(content) != "package main\n" {
		t.Fatal(string(content), e)
	}
	for _, path := range []string{"../outside.go", ".env", "secret.txt"} {
		if _, e := workspaceArchive(map[string]string{path: "x"}); e == nil {
			t.Fatal("unsafe archive path", path)
		}
	}
}

type fixtureWorkspaceExecutor func(context.Context, map[string]string, string) (string, bool, error)

func (f fixtureWorkspaceExecutor) run(ctx context.Context, files map[string]string, cmd string) (string, bool, error) {
	return f(ctx, files, cmd)
}
func TestContainerToolReachesCurrentCandidate(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		w := newStagedWork(&projectTools{files: map[string]string{}})
		if _, _, e := w.runCommand(context.Background(), "go test ./..."); e == nil {
			t.Fatal("unexpected host fallback")
		}
	})
	s, r, src := taskFixture(2)
	s.ToolCalls = 5
	src.executor = fixtureWorkspaceExecutor(func(_ context.Context, files map[string]string, cmd string) (string, bool, error) {
		if files["new.go"] != "package a\n" || cmd != "go test ./..." {
			t.Fatal(files, cmd)
		}
		return "fixture command exit code: 0", true, nil
	})
	var calls int
	r.perform(context.Background(), s, "create and verify", "", func(_ context.Context, i int, p string, _ func(string)) (string, error) {
		if i != 0 {
			t.Fatal("worker not needed")
		}
		calls++
		switch calls {
		case 1:
			return `NYRA_TOOL {"name":"stage_write","path":"new.go","content":"package a\n"}`, nil
		case 2:
			if !strings.Contains(p, "run_command") {
				t.Fatal("missing tool")
			}
			return `NYRA_TOOL {"name":"run_command","command":"go test ./..."}`, nil
		default:
			if !strings.Contains(p, "fixture command exit code: 0") {
				t.Fatal("missing receipt")
			}
			return "Candidate created. Fixture command returned zero.", nil
		}
	}, nil, src)
	v := r.snapshot()
	if v.Status != "completed" || v.CommandRuns != 1 || v.CommandSuccesses != 1 || v.EditActions != 1 {
		t.Fatalf("bad receipt: %+v", v)
	}
}
