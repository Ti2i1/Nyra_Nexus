package core

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"nyra-nexus/desktop/internal/wire"
)

func TestRegistryPreservesWorkingTreeAndReplaysAfterReopen(t *testing.T) {
	local := t.TempDir()
	state := filepath.Join(local, "desktop-v1")
	repo := filepath.Join(local, "project with spaces")
	if output, err := exec.Command("git", "init", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	path := filepath.Join(repo, "untracked.txt")
	if err := os.WriteFile(path, []byte("operator edits"), 0600); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(local, "projects.json")
	if err := os.WriteFile(legacy, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := Open(state)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if duplicate, err := Open(state); err == nil {
		duplicate.Close()
		t.Fatal("duplicate instance acquired the registry")
	}
	if _, err := store.Register("Invalid", local); err == nil {
		t.Fatal("accepted a non-repository directory")
	}
	project, err := store.Register("Inventory", repo)
	if err != nil {
		t.Fatal(err)
	}
	repeated, err := store.Register("Inventory", repo)
	if err != nil || repeated != project {
		t.Fatalf("registration retry changed project: %+v, %v", repeated, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(state)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	projects, err := reopened.Projects("")
	if err != nil || len(projects) != 1 || projects[0] != project {
		t.Fatalf("unexpected projects after reopen: %+v, %v", projects, err)
	}
	events, err := reopened.Events(0)
	if err != nil || len(events) != 1 || events[0].ProjectID != project.ID || events[0].Kind != "project.registered" {
		t.Fatalf("unexpected replay: %+v, %v", events, err)
	}
	events, err = reopened.Events(events[0].Sequence)
	if err != nil || len(events) != 0 {
		t.Fatalf("cursor repeated event: %+v, %v", events, err)
	}
	for file, expected := range map[string]string{legacy: "{}", path: "operator edits"} {
		if contents, err := os.ReadFile(file); err != nil || string(contents) != expected {
			t.Fatalf("changed operator file %s: %q, %v", file, contents, err)
		}
	}
}

func TestUnknownSchemaIsPreserved(t *testing.T) {
	root := privateState(t)
	db, err := sql.Open("sqlite", filepath.Join(root, "registry.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("PRAGMA user_version=99"); err != nil {
		t.Fatal(err)
	}
	if store, err := Open(root); err == nil {
		store.Close()
		t.Fatal("opened unknown schema")
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 99 {
		t.Fatalf("changed unknown schema: version %d, %v", version, err)
	}
}

func TestPipeRejectsIncompatibleAndUnnegotiatedRequests(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, request := range []wire.Request{
		{Version: wire.Version + 1, ID: 1, Method: "engine.hello"},
		{Version: wire.Version, ID: 1, Method: "projects.register"},
	} {
		var input, output bytes.Buffer
		if err := wire.Write(&input, request); err != nil {
			t.Fatal(err)
		}
		if err := Serve(store, &input, &output); err != nil {
			t.Fatal(err)
		}
		var reply wire.Response
		if err := wire.NewReader(&output).Read(&reply); err != nil || reply.Error == "" || reply.ID != 1 {
			t.Fatalf("bad rejection: %+v, %v", reply, err)
		}
	}
}

func TestPipeEnforcesMethodAllowlistAndFrameLimit(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var input, output bytes.Buffer
	for index, method := range []string{"engine.hello", "git.push", "events.replay"} {
		request := wire.Request{Version: wire.Version, ID: uint64(index + 1), Method: method, Params: json.RawMessage("{}")}
		if err := wire.Write(&input, request); err != nil {
			t.Fatal(err)
		}
	}
	if err := Serve(store, &input, &output); err != nil {
		t.Fatal(err)
	}
	reader := wire.NewReader(&output)
	for id, rejected := range []bool{false, true, false} {
		var reply wire.Response
		if err := reader.Read(&reply); err != nil || (reply.Error != "") != rejected || reply.ID != uint64(id+1) {
			t.Fatalf("unexpected reply: %+v, %v", reply, err)
		}
	}
	if err := reader.Read(new(wire.Response)); err != io.EOF {
		t.Fatalf("expected end of stream, got %v", err)
	}
	if err := Serve(store, strings.NewReader(strings.Repeat("x", 2_200_000)), io.Discard); err == nil {
		t.Fatal("oversized frame accepted")
	}
}

func privateState(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	return root
}
