package core

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

// Remote endpoints are explicit, fixed HTTPS destinations. No arbitrary remote
// URL, redirects or ambient proxy credentials are allowed. The local gateway
// option remains available for other providers and official CLI bridges.
func isRemote(endpoint string) bool { return strings.HasPrefix(endpoint, "https://") }
func approvedEndpoint(raw string) (string, error) {
	switch strings.TrimSuffix(raw, "/") {
	case "https://api.openai.com/v1", "https://api.x.ai/v1", "https://api.anthropic.com/v1", "https://generativelanguage.googleapis.com/v1beta/openai":
		return strings.TrimSuffix(raw, "/"), nil
	default:
		return loopbackEndpoint(raw)
	}
}
func providerAuth(req *http.Request, endpoint, key string) {
	if endpoint == "https://api.anthropic.com/v1" {
		req.Header.Set("x-api-key", key)
		req.Header.Set("anthropic-version", "2023-06-01")
	} else {
		authorize(req, key)
	}
}
func teamCompletion(ctx context.Context, p Provider, key, prompt string, maxTokens int, progress func(string), redact func(string) string) (string, error) {
	endpoint, err := approvedEndpoint(p.Endpoint)
	if err != nil {
		return "", err
	}
	if !validKey(key) || isRemote(endpoint) && key == "" {
		return "", errors.New("missing or invalid session API key")
	}
	claude := endpoint == "https://api.anthropic.com/v1"
	responses := endpoint == "https://api.openai.com/v1" || endpoint == "https://api.x.ai/v1"
	path := "/chat/completions"
	if claude {
		path = "/messages"
	} else if responses {
		path = "/responses"
	}
	// Streaming is local only for now. Remote requests are bounded and nonstreaming;
	// provider-specific cost and reasoning-token accounting remains unverified.
	stream := !isRemote(endpoint)
	params := map[string]any{"model": p.Model, "messages": []ChatMessage{{Role: "user", Content: prompt}}, "max_tokens": maxTokens, "stream": stream}
	if responses {
		params = map[string]any{"model": p.Model, "input": prompt, "max_output_tokens": maxTokens, "store": false, "stream": false}
	}
	payload, err := json.Marshal(params)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+path, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	providerAuth(req, endpoint, key)
	client := localClient(5 * time.Minute)
	defer client.CloseIdleConnections()
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("model request failed or timed out")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", providerHTTPError(resp.StatusCode)
	}
	if strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		return readTeamStream(resp.Body, progress, redact)
	}
	const limit = 256 * 1024
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit {
		return "", errors.New("model response missing or too large")
	}
	var body struct {
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if json.Unmarshal(data, &body) != nil {
		return "", errors.New("invalid model response")
	}
	var text string
	if claude {
		for _, part := range body.Content {
			if part.Type == "text" {
				text += part.Text
			}
		}
	} else if responses {
		for _, item := range body.Output {
			if item.Type == "message" {
				for _, part := range item.Content {
					if part.Type == "output_text" {
						text += part.Text
					}
				}
			}
		}
	} else if len(body.Choices) > 0 {
		text = body.Choices[0].Message.Content
	}
	if strings.TrimSpace(text) == "" {
		return "", errors.New("model returned no answer text; increase output tokens or adjust reasoning settings")
	}
	if len(text) > 32768 {
		return "", errors.New("model output exceeds limit")
	}
	return redact(text), nil
}
func readTeamStream(body io.Reader, progress func(string), redact func(string) string) (string, error) {
	const limit = 512 * 1024
	lr := &io.LimitedReader{R: body, N: limit + 1}
	scan := bufio.NewScanner(lr)
	scan.Buffer(make([]byte, 4096), 65536)
	var out strings.Builder
	done := false
	last := time.Time{}
	for scan.Scan() {
		line := scan.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			done = true
			break
		}
		var item struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &item) != nil {
			return "", errors.New("invalid streaming response")
		}
		if len(item.Choices) == 0 {
			continue
		}
		out.WriteString(item.Choices[0].Delta.Content)
		if out.Len() > 32768 {
			return "", errors.New("model output exceeds limit")
		}
		if time.Since(last) > 100*time.Millisecond {
			progress(out.String())
			last = time.Now()
		}
	}
	if scan.Err() != nil || lr.N <= 0 || !done {
		return "", errors.New("model stream ended without completion")
	}
	if strings.TrimSpace(out.String()) == "" {
		return "", errors.New("model returned no answer text")
	}
	return redact(out.String()), nil
}
