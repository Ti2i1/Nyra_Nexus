package peer

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"nyra-nexus/desktop/internal/core"
	"nyra-nexus/desktop/internal/wire"
)

func TestCoreChild(t *testing.T) {
	dir := os.Getenv("NYRA_CORE_TEST_DIR")
	if dir == "" {
		return
	}
	store, err := core.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := core.Serve(store, os.Stdin, os.Stdout); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	os.Exit(0)
}

func TestCrashAndReconnectPreserveProjectEvents(t *testing.T) {
	local := t.TempDir()
	state := filepath.Join(local, "state")
	repo := filepath.Join(local, "repo")
	if output, err := exec.Command("git", "init", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	start := func() *Client {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestCoreChild$")
		cmd.Env = append(os.Environ(), "NYRA_CORE_TEST_DIR="+state)
		client, health, err := Start(cmd)
		if err != nil || health.ProtocolVersion != wire.Version || health.Execution != "unavailable" {
			t.Fatalf("core handshake: %+v, %v", health, err)
		}
		t.Cleanup(client.Close)
		return client
	}
	client := start()
	var project core.Project
	if err := client.Call("projects.register", core.RegisterParams{Name: "Demo", Root: repo}, &project); err != nil {
		t.Fatal(err)
	}
	if err := client.command.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	var events []core.Event
	if err := client.Call("events.replay", core.EventCursor{}, &events); err == nil {
		t.Fatal("dead child was reported healthy")
	}
	client = start()
	if err := client.Call("events.replay", core.EventCursor{}, &events); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].ProjectID != project.ID {
		t.Fatalf("wrong events after reconnect: %+v", events)
	}
	var projects []core.Project
	if err := client.Call("projects.list", core.ProjectCursor{}, &projects); err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0] != project {
		t.Fatalf("wrong project after reconnect: %+v", projects)
	}
}
