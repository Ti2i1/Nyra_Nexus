package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestChatTransport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" {
			t.Error("incorrect chat request")
			w.WriteHeader(404)
			return
		}
		if r.Header.Get("Authorization") != "Bearer fixture-key" {
			w.WriteHeader(401)
			fmt.Fprint(w, "secret error body")
			return
		}
		var p struct {
			Model     string        `json:"model"`
			Messages  []ChatMessage `json:"messages"`
			MaxTokens int           `json:"max_tokens"`
			Stream    bool          `json:"stream"`
		}
		if json.NewDecoder(r.Body).Decode(&p) != nil || p.Model != "local" || p.MaxTokens != 128 || len(p.Messages) != 1 || p.Messages[0].Content != "hello" || p.Stream {
			t.Error("unexpected request body")
			w.WriteHeader(400)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"hello from model fixture"}}]}`)
	}))
	defer server.Close()
	messages := []ChatMessage{{"user", "hello"}}
	result, err := complete(context.Background(), server.URL+"/v1", "local", "fixture-key", messages, 128)
	if err != nil || result != "hello from model fixture" {
		t.Fatalf("unexpected result %q, %v", result, err)
	}
	_, err = complete(context.Background(), server.URL+"/v1", "local", "", messages, 128)
	if err == nil || !strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "secret error body") {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestChatDoesNotFollowRedirect(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("redirect followed") }))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 307) }))
	defer source.Close()
	if _, err := complete(context.Background(), source.URL+"/v1", "model", "key", []ChatMessage{{"user", "test"}}, 128); err == nil {
		t.Fatal("redirect accepted")
	}
}
func TestChatCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	defer server.Close()
	if _, err := complete(ctx, server.URL+"/v1", "model", "", []ChatMessage{{"user", "test"}}, 128); err == nil {
		t.Fatal("cancelled call accepted")
	}
}
func TestChatResponseLimits(t *testing.T) {
	for _, body := range []string{`{"choices":[]}`, `{"choices":[{"message":{"content":""}}]}`, strings.Repeat("x", 257*1024), `{"choices":[{"message":{"content":"` + strings.Repeat("a", 33000) + `"}}]}`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		_, err := complete(context.Background(), server.URL+"/v1", "model", "", []ChatMessage{{"user", "test"}}, 128)
		server.Close()
		if err == nil {
			t.Fatal("bad response accepted")
		}
	}
}
func TestChatValidation(t *testing.T) {
	p := ChatParams{strings.Repeat("a", 32), []ChatMessage{{"user", "hi"}, {"assistant", "hello"}, {"user", "again"}}, 128}
	if err := validateChat(p); err != nil {
		t.Fatal(err)
	}
	p.Messages[0].Role = "system"
	if validateChat(p) == nil {
		t.Fatal("system role accepted")
	}
	p.Messages[0].Role = "user"
	p.Messages[0].Content = strings.Repeat("a", 25*1024)
	if validateChat(p) == nil {
		t.Fatal("oversized history accepted")
	}
	if validKey("abc\r\nAuthorization: secret") || validKey(strings.Repeat("x", 4097)) {
		t.Fatal("invalid key accepted")
	}
}
