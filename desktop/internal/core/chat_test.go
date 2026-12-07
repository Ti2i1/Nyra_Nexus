package core

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSessionCredentialAndAsyncChat(t *testing.T) {
	gate := make(chan struct{})
	defer close(gate)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(401)
			return
		}
		if r.URL.Path == "/v1/models" {
			fmt.Fprint(w, `{"data":[{"id":"model"}]}`)
			return
		}
		select {
		case <-gate:
		case <-r.Context().Done():
			return
		case <-time.After(time.Second):
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"fixture"}}]}`)
	}))
	defer server.Close()
	root := privateState(t)
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	p, err := s.SaveProvider(Provider{Name: "local", Endpoint: server.URL + "/v1", Model: "model", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Discover(DiscoveryParams{Endpoint: p.Endpoint, ID: p.ID}); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected auth error, got %v", err)
	}
	if err = s.SetCredential(ProviderCredential{p.ID, "test-key"}); err != nil {
		t.Fatal(err)
	}
	if result, err := s.Discover(DiscoveryParams{Endpoint: p.Endpoint, ID: p.ID}); err != nil || len(result.Models) != 1 {
		t.Fatalf("discovery: %+v %v", result, err)
	}
	job, err := s.StartChat(ChatParams{p.ID, []ChatMessage{{"user", "hi"}}, 128})
	if err != nil || job.Status != "running" {
		t.Fatalf("start: %+v %v", job, err)
	}
	if _, err = s.StartChat(ChatParams{p.ID, []ChatMessage{{"user", "hi"}}, 128}); err == nil {
		t.Fatal("parallel chat accepted")
	}
	if _, err = s.Providers(""); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		job, err = s.ChatStatus(job.ID)
		if err != nil {
			t.Fatal(err)
		}
		if job.Status != "running" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if job.Status != "completed" || job.Content != "fixture" {
		t.Fatalf("chat: %+v", job)
	}
	p.Endpoint = "http://127.0.0.1:1/v1"
	if _, err = s.SaveProvider(p); err != nil {
		t.Fatal(err)
	}
	if key := s.keyFor(p.ID, p.Endpoint); key != "" {
		t.Fatal("credential reused on changed endpoint")
	}
	if err = s.RemoveProvider(p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.StartChat(ChatParams{p.ID, []ChatMessage{{"user", "hi"}}, 128}); err == nil {
		t.Fatal("deleted profile used")
	}
}
