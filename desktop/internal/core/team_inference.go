package core

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	case "codex://local", "https://api.openai.com/v1", "https://api.x.ai/v1", "https://api.anthropic.com/v1", "https://generativelanguage.googleapis.com/v1beta/openai":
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
	if p.Endpoint == "codex://local" {
		return codexCompletion(ctx, p.Model, prompt, progress, redact)
	}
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
	addLocalOptions(params, p, stream)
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
	client := localClient(providerTimeout(p))
	defer client.CloseIdleConnections()
	sentAt := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if !isRemote(endpoint) {
			return "", &retryError{"local model request failed or connection lost"}
		}
		return "", errors.New("model request failed or timed out")
	}
	defer resp.Body.Close()
	trace(ctx, "http", fmt.Sprintf("status=%d headers_ms=%d", resp.StatusCode, time.Since(sentAt).Milliseconds()))
	if resp.StatusCode != 200 {
		if resp.StatusCode == 429 && isRemote(endpoint) {
			return "", &providerFailure{"provider_rate_limit", "External provider returned HTTP 429; pause this provider and resume later"}
		}
		return "", providerHTTPError(resp.StatusCode)
	}
	if strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		return readCompletionStream(ctx, resp.Body, progress, redact)
	}
	const limit = 256 * 1024
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit {
		return "", errors.New("model response missing or too large")
	}
	var body struct {
		Usage      *completionUsage `json:"usage"`
		Status     string           `json:"status"`
		StopReason string           `json:"stop_reason"`
		Output     []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				Reasoning string `json:"reasoning_content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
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
	reason := body.StopReason
	reasoning := 0
	if len(body.Choices) > 0 {
		reason = body.Choices[0].FinishReason
		reasoning = len(body.Choices[0].Message.Reasoning)
	}
	if body.Status == "incomplete" || reason == "max_tokens" {
		reason = "length"
	}
	if err := checkAnswer(ctx, text, reason, reasoning, body.Usage); err != nil {
		return "", err
	}
	if len(text) > 32768 {
		return "", errors.New("model output exceeds limit")
	}
	return redact(text), nil
}
func readTeamStream(body io.Reader, progress func(string), redact func(string) string) (string, error) {
	return readCompletionStream(context.Background(), body, progress, redact)
}
func readCompletionStream(ctx context.Context, body io.Reader, progress func(string), redact func(string) string) (string, error) {
	lr := &io.LimitedReader{R: body, N: 2*1024*1024 + 1}
	scan := bufio.NewScanner(lr)
	scan.Buffer(make([]byte, 4096), 256*1024)
	var out strings.Builder
	done := false
	last := time.Time{}
	reason := ""
	reasoning := 0
	var usage *completionUsage
	first := true
	for scan.Scan() {
		if err := ctx.Err(); err != nil {
			return "", err
		}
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
					Content      string `json:"content"`
					Reasoning    string `json:"reasoning_content"`
					ReasoningAlt string `json:"reasoning"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Usage *completionUsage `json:"usage"`
			Error json.RawMessage  `json:"error"`
		}
		if json.Unmarshal([]byte(data), &item) != nil {
			trace(ctx, "stream.error", "class=invalid_json")
			return "", &retryError{"invalid streaming JSON; retry within approved local allowance"}
		}
		if len(item.Error) > 0 && string(item.Error) != "null" {
			if e := classifiedProviderError(string(item.Error)); e != nil {
				return "", e
			}
			trace(ctx, "stream.error", "class=provider_error")
			return "", &retryError{"provider returned an error during streaming; retry within approved local allowance"}
		}
		if item.Usage != nil {
			usage = item.Usage
		}
		if len(item.Choices) == 0 {
			continue
		}
		choice := item.Choices[0]
		if first && (choice.Delta.Content != "" || choice.Delta.Reasoning != "" || choice.Delta.ReasoningAlt != "") {
			recordFirstDelta(ctx)
			first = false
		}
		reasoning += len(choice.Delta.Reasoning) + len(choice.Delta.ReasoningAlt)
		out.WriteString(choice.Delta.Content)
		if choice.FinishReason != nil {
			reason = *choice.FinishReason
		}
		if out.Len() > 32768 {
			return "", errors.New("model output exceeds display limit; reduce task size")
		}
		if time.Since(last) > 100*time.Millisecond {
			updateMetrics(ctx, out.Len(), reasoning)
			if progress != nil {
				progress(out.String())
			}
			last = time.Now()
		}
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	terminal := reason == "stop" || reason == "length" || reason == "max_tokens" || reason == "end_turn" || reason == "stop_sequence" || reason == "content_filter" || reason == "tool_calls"
	if scan.Err() != nil || lr.N <= 0 || (!done && !terminal) {
		updateMetrics(ctx, out.Len(), reasoning)
		recordUsage(ctx, usage)
		trace(ctx, "stream.incomplete", fmt.Sprintf("done=%t terminal_reason_present=%t visible_bytes=%d", done, reason != "", out.Len()))
		return "", &retryError{"model stream ended without completion"}
	}
	if !done {
		trace(ctx, "stream.terminal_eof", "clean EOF after explicit finish_reason; provider omitted DONE")
	}
	if err := checkAnswer(ctx, out.String(), reason, reasoning, usage); err != nil {
		return "", err
	}
	return redact(out.String()), nil
}
