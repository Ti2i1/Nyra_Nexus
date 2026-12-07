package core

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTeamRegistryAndRealHTTPFixture(t *testing.T) {
	root := privateState(t)
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	projectPath := filepath.Join(t.TempDir(), "new project")
	p, err := s.CreateProject("New", projectPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(projectPath, ".git")); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateProject("New", projectPath); err == nil {
		t.Fatal("overwrote existing directory")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture-key" {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ROLE: Developer\nFixture proposal"}}]}`)
	}))
	defer server.Close()
	provider, err := s.SaveProvider(Provider{Name: "Fixture", Model: "fixture", Endpoint: server.URL + "/v1", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCredential(ProviderCredential{provider.ID, "fixture-key"}); err != nil {
		t.Fatal(err)
	}
	team := sampleTeam()
	for i := range team.Agents {
		team.Agents[i].ProviderID = provider.ID
	}
	team, err = s.SaveTeam(team)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.StartTeam(TeamRunParams{TeamID: team.ID, ProjectID: p.ID, Goal: "fixture"}); err == nil {
		t.Fatal("started without egress approval")
	}
	run, err := s.StartTeam(TeamRunParams{TeamID: team.ID, ProjectID: p.ID, Goal: "fixture", ApproveEgress: true})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 300 && s.teamBusy(); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	result, err := s.TeamStatus()
	if err != nil || result.ID != run.ID || result.Status != "completed" || result.Calls != 6 || s.teamBusy() {
		t.Fatalf("run: %+v, %v", result, err)
	}
	requests := map[string]bool{}
	for _, row := range s.debug.snapshot() {
		if row.RunID != run.ID {
			t.Fatalf("unmatched run diagnostic: %+v", row)
		}
		if row.Kind == "request" && row.RequestID != "" {
			requests[row.RequestID] = true
		}
	}
	if len(requests) != 6 {
		t.Fatalf("expected six distinct request IDs, got %d", len(requests))
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	stored, err := reopened.TeamStatus()
	if err != nil || stored.ID != run.ID || stored.Status != "completed" {
		t.Fatalf("lost run %+v %v", stored, err)
	}
	teams, err := reopened.Teams()
	if err != nil || len(teams) != 1 || teams[0].ID != team.ID {
		t.Fatalf("lost team %+v %v", teams, err)
	}
	if key := reopened.keyFor(provider.ID, provider.Endpoint); key != "" {
		t.Fatal("session credential persisted")
	}
}
