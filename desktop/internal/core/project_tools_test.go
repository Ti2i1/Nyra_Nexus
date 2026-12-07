package core

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApprovedProjectSnapshots(t *testing.T) {
	root := t.TempDir()
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "main.go"), []byte("original source"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "other.go"), []byte("not approved"), 0600); err != nil {
		t.Fatal(err)
	}
	tools, err := snapshotProjectFiles(root, []string{"main.go"})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "main.go"), []byte("changed after approval"), 0600); err != nil {
		t.Fatal(err)
	}
	text, err := tools.call(projectToolRequest{Name: "read_file", Path: "main.go"})
	if err != nil || !strings.Contains(text, "original source") {
		t.Fatal(text, err)
	}
	for _, path := range []string{"other.go", "../other.go", ".git/config", ".env", "MAIN.GO"} {
		if _, err = tools.call(projectToolRequest{Name: "read_file", Path: path}); err == nil {
			t.Fatal("unapproved path accepted", path)
		}
	}
	for _, path := range []string{"../outside.go", ".env", "credentials.json", "private.pem", "main.go/child.go"} {
		if _, err = snapshotProjectFiles(root, []string{path}); err == nil {
			t.Fatal("unsafe snapshot", path)
		}
	}
	if _, err = tools.call(projectToolRequest{Name: "shell", Path: "main.go"}); err == nil {
		t.Fatal("arbitrary tool accepted")
	}
	if text, err = tools.call(projectToolRequest{Name: "list_files"}); err != nil || text != `["main.go"]` {
		t.Fatal(text, err)
	}
}
func TestLinkedProjectSnapshotRejected(t *testing.T) {
	root := t.TempDir()
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "outside.go")
	if err = os.WriteFile(other, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(other, filepath.Join(root, "link.go")); err != nil {
		t.Skip("symlink creation unavailable", err)
	}
	if _, err = snapshotProjectFiles(root, []string{"link.go"}); err == nil {
		t.Fatal("read symlink")
	}
}
func TestTeamRequestsApprovedFileAndContinues(t *testing.T) {
	spec := sampleTeam()
	spec.ToolCalls = 2
	tools := &projectTools{files: map[string]string{"main.go": "SOURCE_MARKER"}}
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	calls := 0
	r.perform(context.Background(), spec, "read project", "", func(_ context.Context, i int, prompt string, _ func(string)) (string, error) {
		calls++
		switch calls {
		case 1:
			if !strings.Contains(prompt, "read_file") {
				t.Fatal("missing tool instruction")
			}
			return `NYRA_TOOL {"name":"read_file","path":"main.go"}`, nil
		case 2:
			if !strings.Contains(prompt, "SOURCE_MARKER") {
				t.Fatal("tool result absent")
			}
			return "lead plan", nil
		}
		return "ROLE: Developer\nproposal", nil
	}, nil, tools)
	v := r.snapshot()
	if v.Status != "completed" || v.ToolActions != 1 || v.Calls != 7 {
		t.Fatalf("unexpected result %+v", v)
	}
	if len(v.Events) == 0 {
		t.Fatal("no trace")
	}
	found := false
	for _, e := range v.Events {
		if e.Kind == "tool.result" {
			found = true
		}
	}
	if !found {
		t.Fatal("no tool trace")
	}
}
func TestToolBudgetCannotBeBypassed(t *testing.T) {
	spec := sampleTeam()
	spec.ToolCalls = 1
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 5)}}
	r.perform(context.Background(), spec, "goal", "", func(context.Context, int, string, func(string)) (string, error) {
		return `NYRA_TOOL {"name":"read_file","path":"../private.go"}`, nil
	}, nil, &projectTools{files: map[string]string{"main.go": "fixture"}})
	v := r.snapshot()
	if v.Status != "failed" || v.Calls != 2 || v.ToolActions != 1 || v.Agents[0].Status != "failed" {
		t.Fatalf("bad tool cap %+v", v)
	}
}
func TestExtendedRoundsStayWithinFrame(t *testing.T) {
	spec := sampleTeam()
	spec.Rounds = 4
	spec.Retries = 3
	spec.ToolCalls = 2
	for len(spec.Agents) < 8 {
		a := spec.Agents[0]
		a.Name += strings.Repeat("x", len(spec.Agents))
		spec.Agents = append(spec.Agents, a)
	}
	if err := validateTeam(spec); err != nil {
		t.Fatal(err)
	}
	r := teamRuntime{run: TeamRun{Status: "running", Agents: make([]AgentView, 8)}}
	r.perform(context.Background(), spec, strings.Repeat("<", 4000), strings.Repeat("<", 6000), func(context.Context, int, string, func(string)) (string, error) {
		return strings.Repeat("<", 32768), nil
	}, nil)
	v := r.snapshot()
	data, err := json.Marshal(v)
	if err != nil || len(data) > 480*1024 || v.EventsDropped == 0 || v.Status != "completed" {
		t.Fatalf("frame %d dropped %d status %s err %v", len(data), v.EventsDropped, v.Status, err)
	}
	for i, e := range v.Events {
		if e.Sequence != v.EventsDropped+i+1 {
			t.Fatal("non-monotonic sequence")
		}
	}
}
