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

// API keys are never stored as plaintext in SQLite or logs. Optional Windows DPAPI persistence is handled separately.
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
		return &retryError{"HTTP 429: provider busy or rate limited"}
	default:
		if status >= 500 && status <= 599 {
			return &retryError{fmt.Sprintf("provider returned HTTP %d", status)}
		}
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
	ID         string           `json:"id"`
	Status     string           `json:"status"`
	Content    string           `json:"content"`
	Error      string           `json:"error"`
	DurationMS int64            `json:"durationMs"`
	Metrics    InferenceMetrics `json:"metrics"`
}

func validateChat(p ChatParams) error {
	if len(p.ProviderID) != 32 || len(p.Messages) == 0 || len(p.Messages) > 64 || p.MaxTokens < 1 || p.MaxTokens > 32768 {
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
	return completeChat(ctx, endpoint, model, key, messages, maxTokens, Provider{}, nil)
}

func completeChat(ctx context.Context, endpoint, model, key string, messages []ChatMessage, maxTokens int, options Provider, progress func(string)) (string, error) {
	if !validKey(key) {
		return "", errors.New("invalid API key")
	}
	params := map[string]any{"model": model, "messages": messages, "max_tokens": maxTokens, "stream": progress != nil}
	addLocalOptions(params, options, progress != nil)
	payload, err := json.Marshal(params)
	if err != nil {
		return "", errors.New("could not encode chat request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", errors.New("invalid chat endpoint")
	}
	req.Header.Set("Content-Type", "application/json")
	authorize(req, key)
	client := localClient(providerTimeout(options))
	defer client.CloseIdleConnections()
	sentAt := time.Now()
	response, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("model request failed or timed out; check local server activity")
	}
	defer response.Body.Close()
	trace(ctx, "http", fmt.Sprintf("status=%d headers_ms=%d", response.StatusCode, time.Since(sentAt).Milliseconds()))
	if response.StatusCode != http.StatusOK {
		return "", providerHTTPError(response.StatusCode)
	}
	if strings.Contains(response.Header.Get("Content-Type"), "text/event-stream") {
		return readCompletionStream(ctx, response.Body, progress, func(s string) string { return s })
	}
	const limit = 256 * 1024
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil || len(data) > limit {
		return "", errors.New("model response unavailable or exceeds limit")
	}
	var body struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				Reasoning string `json:"reasoning_content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage *completionUsage `json:"usage"`
	}
	if json.Unmarshal(data, &body) != nil || len(body.Choices) == 0 {
		return "", errors.New("invalid chat completion response")
	}
	choice := body.Choices[0]
	content := choice.Message.Content
	if err := checkAnswer(ctx, content, choice.FinishReason, len(choice.Message.Reasoning), body.Usage); err != nil {
		return "", err
	}

	if len(content) > 32*1024 {
		return "", errors.New("model answer exceeds display limit")
	}
	return content, nil
}
