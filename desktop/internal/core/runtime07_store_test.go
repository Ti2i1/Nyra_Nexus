package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Exercises real registry transactions with a deterministic HTTP fixture. No
// generated code is executed; the original folder must remain byte-identical.
func TestTaskCheckpointRegistryResume(t *testing.T) {
	root := privateState(t)
	projectDir := t.TempDir()
	file := filepath.Join(projectDir, "a.go")
	original := "package a\nconst X=1\n"
	if e := os.WriteFile(file, []byte(original), 0600); e != nil {
		t.Fatal(e)
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
			t.Error(e)
			w.WriteHeader(400)
			return
		}
		text := ""
		switch calls.Add(1) {
		case 1:
			text = `NYRA_TOOL {"name":"delegate_task","agent":1,"mode":"edit","task":"Change X in a.go","acceptance":"X=2","dependsOn":[1]}`
		case 2:
			text = "Delegated edit"
		case 3:
			text = `NYRA_TOOL {"name":"stage_replace","path":"a.go","old":"X=1","new":"X=2"}`
		case 4:
			text = "BLOCKED: fixture interruption after edit"
		case 5:
			var prompt string
			for _, m := range req.Messages {
				prompt += m.Content
			}
			if !strings.Contains(prompt, "const X=2") {
				t.Error("restored candidate not available to worker")
			}
			text = "Retained candidate edit complete"
		default:
			t.Error("unexpected model request")
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": text}, "finish_reason": "stop"}}})
	}))
	defer server.Close()
	s, e := Open(root)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			_ = s.Close()
		}
	}()
	p, e := s.Folder("Fixture", projectDir, false)
	if e != nil {
		t.Fatal(e)
	}
	pv, e := s.SaveProvider(Provider{Name: "Fixture", Model: "fixture", Endpoint: server.URL + "/v1", Enabled: true})
	if e != nil {
		t.Fatal(e)
	}
	team := sampleTeam()
	team.Agents = team.Agents[:2]
	team.TaskMode = true
	team.TaskLimit = 6
	team.ToolCalls = 4
	team.StageEdits = true
	team.RequireEvidence = true
	for i := range team.Agents {
		team.Agents[i].ProviderID = pv.ID
	}
	team, e = s.SaveTeam(team)
	if e != nil {
		t.Fatal(e)
	}
	initial, e := s.StartTeam(TeamRunParams{TeamID: team.ID, ProjectID: p.ID, Goal: "Change X in a.go", ApprovedFiles: []string{"a.go"}, ApproveEgress: true})
	if e != nil {
		t.Fatal(e)
	}
	wait := func() TeamRun {
		t.Helper()
		until := time.Now().Add(5 * time.Second)
		for s.teamBusy() && time.Now().Before(until) {
			time.Sleep(10 * time.Millisecond)
		}
		v, e := s.TeamStatus()
		if e != nil || s.teamBusy() {
			t.Fatalf("run not finished %+v %v", v, e)
		}
		return v
	}
	first := wait()
	if first.Status != "failed" || !first.ResumeAvailable || first.Calls != 4 || first.Report == "" {
		t.Fatalf("unexpected first run %+v", first)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = nil
	s, e = Open(root)
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.ResumeInfo(initial.ID)
	if e != nil || info.RemainingCalls != first.MaxCalls-first.Calls {
		t.Fatalf("checkpoint missing %+v %v", info, e)
	}
	if _, e = s.ResumeTeam(ResumeRequest{ID: initial.ID}); e == nil {
		t.Fatal("resume without approval")
	}
	if e = os.WriteFile(file, []byte("package a\nconst X=9\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.ResumeTeam(ResumeRequest{ID: initial.ID, ApproveEgress: true}); e == nil {
		t.Fatal("stale source accepted")
	}
	if e = os.WriteFile(file, []byte(original), 0600); e != nil {
		t.Fatal(e)
	}
	next, e := s.ResumeTeam(ResumeRequest{ID: initial.ID, ApproveEgress: true})
	if e != nil {
		t.Fatal(e)
	}
	last := wait()
	if last.ID != next.ID || last.Status != "completed" || last.Calls != 5 || last.Tasks[0].Calls != first.Tasks[0].Calls || last.Tasks[1].Edits != 1 || last.CandidatePath == "" {
		t.Fatalf("bad resume %+v", last)
	}
	if _, e = s.ResumeInfo(initial.ID); e == nil {
		t.Fatal("old allowance still resumable")
	}
	data, e := os.ReadFile(file)
	if e != nil || string(data) != original {
		t.Fatal("original project changed")
	}
	data, e = os.ReadFile(filepath.Join(last.CandidatePath, "a.go"))
	if e != nil || string(data) != "package a\nconst X=2\n" {
		t.Fatalf("candidate missing: %s %v", data, e)
	}
}
