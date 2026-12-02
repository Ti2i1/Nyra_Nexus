package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Credentials are session-only in this slice. They never enter SQLite or logs.
func validKey(key string) bool {
	return len(key) <= 4096 && utf8.ValidString(key) && !strings.ContainsFunc(key, unicode.IsControl) && strings.TrimSpace(key) == key
}

func localClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func authorize(req *http.Request, key string) {
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
}

func providerHTTPError(status int) error {
	switch status {
	case 401, 403:
		return fmt.Errorf("HTTP %d: authentication rejected. Configure the provider's API key in Providers, then retry", status)
	case 429:
		return errors.New("HTTP 429: local provider busy or rate limited")
	default:
		return fmt.Errorf("provider returned HTTP %d", status)
	}
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type ChatParams struct {
	ProviderID string        `json:"providerId"`
	Messages   []ChatMessage `json:"messages"`
	MaxTokens  int           `json:"maxTokens"`
}
type ChatState struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	Content    string `json:"content"`
	Error      string `json:"error"`
	DurationMS int64  `json:"durationMs"`
}

func validateChat(p ChatParams) error {
	if len(p.ProviderID) != 32 || len(p.Messages) == 0 || len(p.Messages) > 64 || p.MaxTokens < 1 || p.MaxTokens > 2048 {
		return errors.New("invalid chat request")
	}
	total := 0
	for i, m := range p.Messages {
		expected := "user"
		if i%2 == 1 {
			expected = "assistant"
		}
		if m.Role != expected || strings.TrimSpace(m.Content) == "" || !utf8.ValidString(m.Content) {
			return errors.New("chat must alternate user and assistant messages")
		}
		total += len(m.Content)
	}
	if p.Messages[len(p.Messages)-1].Role != "user" || total > 24*1024 {
		return errors.New("chat exceeds context limit or has no final user message; start a new conversation")
	}
	return nil
}

// Text-only OpenAI-compatible inference. No tools, file access or execution.
// Endpoint must have been validated as a literal loopback URL by the caller.
func complete(ctx context.Context, endpoint, model, key string, messages []ChatMessage, maxTokens int) (string, error) {
	if !validKey(key) {
		return "", errors.New("invalid API key")
	}
	payload, err := json.Marshal(struct {
		Model     string        `json:"model"`
		Messages  []ChatMessage `json:"messages"`
		MaxTokens int           `json:"max_tokens"`
		Stream    bool          `json:"stream"`
	}{model, messages, maxTokens, false})
	if err != nil {
		return "", errors.New("could not encode chat request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", errors.New("invalid chat endpoint")
	}
	req.Header.Set("Content-Type", "application/json")
	authorize(req, key)
	client := localClient(5 * time.Minute)
	defer client.CloseIdleConnections()
	response, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("model request failed or timed out; check local server activity")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", providerHTTPError(response.StatusCode)
	}
	const limit = 256 * 1024
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil || len(data) > limit {
		return "", errors.New("model response unavailable or exceeds limit")
	}
	var body struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(data, &body) != nil || len(body.Choices) == 0 {
		return "", errors.New("invalid chat completion response")
	}
	content := body.Choices[0].Message.Content
	if strings.TrimSpace(content) == "" {
		return "", errors.New("model returned no answer text; check reasoning settings and output token limit")
	}
	if len(content) > 32*1024 {
		return "", errors.New("model answer exceeds display limit")
	}
	return content, nil
}
