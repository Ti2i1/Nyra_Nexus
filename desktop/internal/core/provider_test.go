package core

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryUpgradeBacksUpVersionOne(t *testing.T) {
	root := privateState(t)
	path := filepath.Join(root, "registry.sqlite3")
	database, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(registryMigrations[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(
		"INSERT INTO projects(id,name,root,created_at) VALUES('fixture','Existing','/repo','2026-12-02T00:00:00Z')",
	); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	projects, err := store.Projects("")
	if err != nil || len(projects) != 1 || projects[0].ID != "fixture" {
		t.Fatalf("migration changed existing project: %+v, %v", projects, err)
	}
	snapshots, err := filepath.Glob(filepath.Join(root, "backups", "registry-v1-*.sqlite3"))
	if err != nil || len(snapshots) != 1 {
		t.Fatalf("migration backup: %v, %v", snapshots, err)
	}
	prior, err := sql.Open("sqlite", snapshots[0])
	if err != nil {
		t.Fatal(err)
	}
	defer prior.Close()
	var version int
	var name string
	if err := prior.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 1 {
		t.Fatalf("wrong backup schema: %v, %v", version, err)
	}
	if err := prior.QueryRow("SELECT name FROM projects WHERE id='fixture'").Scan(&name); err != nil || name != "Existing" {
		t.Fatalf("wrong backup project: %q, %v", name, err)
	}
}

func TestProviderProfileSaveUpdateAndRemove(t *testing.T) {
	root := filepath.Join(t.TempDir(), "state")
	store, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := store.SaveProvider(Provider{Name: "Coder", Endpoint: "http://localhost:9000/v1/", Model: "local"})
	if err != nil || profile.ID == "" || profile.Enabled || profile.Endpoint != "http://127.0.0.1:9000/v1" {
		t.Fatalf("invalid saved profile: %+v, %v", profile, err)
	}
	profile.Enabled = true
	if _, err := store.SaveProvider(profile); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	items, err := reopened.Providers("")
	if err != nil || len(items) != 1 || items[0] != profile {
		t.Fatalf("profile lost after reopen: %+v, %v", items, err)
	}
	if err := reopened.RemoveProvider(profile.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.SaveProvider(profile); err == nil {
		t.Fatal("stale edit recreated a deleted profile")
	}
}

func TestDiscoveryUsesOnlyLoopbackModelMetadata(t *testing.T) {
	for _, invalid := range []string{
		"http://example.org:8080/v1", "http://127.0.0.1:8080/v1?token=secret",
		"http://user:secret@127.0.0.1:8080/v1", "http://127.0.0.1:8080/v1#x",
		"http://127.0.0.1:8080/openai", "http://127.0.0.1:8080/v%31", "https://127.0.0.1:8080/v1",
	} {
		if _, err := loopbackEndpoint(invalid); err == nil {
			t.Errorf("accepted invalid endpoint: %s", invalid)
		}
	}
	for _, check := range []struct {
		name string
		code int
		body string
	}{
		{"models", 200, `{"data":[{"id":"fixture"},{"id":"fixture"}]}`},
		{"redirect", 302, ""},
		{"authorization", 401, "provider secret should stay out of errors"},
		{"malformed", 200, `{"unexpected":"payload"}`},
		{"oversized", 200, strings.Repeat("x", 66000)},
	} {
		t.Run(check.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "" {
					t.Errorf("unexpected discovery request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(404)
					return
				}
				if check.code == 302 {
					w.Header().Set("Location", "/redirected")
				}
				w.WriteHeader(check.code)
				_, err := fmt.Fprint(w, check.body)
				if err != nil && !errors.Is(err, os.ErrClosed) {
					t.Logf("response terminated: %v", err)
				}
			}))
			defer server.Close()
			result, err := CheckProvider(server.URL + "/v1")
			if check.name == "models" {
				if err != nil || len(result.Models) != 1 || result.Models[0] != "fixture" {
					t.Fatalf("invalid discovery: %+v, %v", result, err)
				}
			} else if err == nil || strings.Contains(err.Error(), "provider secret") {
				t.Fatalf("invalid failure: %v", err)
			}
		})
	}
}
