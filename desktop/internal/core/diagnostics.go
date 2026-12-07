package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Metadata only: no prompts, response text, HTTP headers, raw provider errors or keys.
type DebugEntry struct {
	Sequence  uint64 `json:"sequence"`
	TaskID    int    `json:"taskId,omitempty"`
	RunID     string `json:"runId,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	At        string `json:"at"`
	Scope     string `json:"scope"`
	Kind      string `json:"kind"`
	Detail    string `json:"detail"`
}
type debugLog struct {
	mu      sync.Mutex
	entries []DebugEntry
	next    uint64
}

func (d *debugLog) add(scope, kind, detail string) {
	d.addFor(scope, kind, detail, "", "")
}

func (d *debugLog) addFor(scope, kind, detail, runID, requestID string) {
	d.addTask(scope, kind, detail, runID, requestID, 0)
}
func (d *debugLog) addTask(scope, kind, detail, runID, requestID string, taskID int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.next++
	d.entries = append(d.entries, DebugEntry{Sequence: d.next, TaskID: taskID, At: time.Now().UTC().Format(time.RFC3339Nano), Scope: scope, Kind: kind, Detail: detail, RunID: runID, RequestID: requestID})
	if len(d.entries) > 300 {
		d.entries = append([]DebugEntry(nil), d.entries[len(d.entries)-300:]...)
	}
}
func (d *debugLog) snapshot() []DebugEntry {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]DebugEntry{}, d.entries...)
}

type traceKey struct{}

func trace(ctx context.Context, kind, detail string) {
	if cb, ok := ctx.Value(traceKey{}).(func(string, string)); ok {
		cb(kind, detail)
	}
}
func (s *Store) traced(ctx context.Context, scope string) context.Context {
	return s.tracedRequest(ctx, scope, "", "")
}
func (s *Store) tracedRequest(ctx context.Context, scope, runID, requestID string) context.Context {
	return context.WithValue(ctx, traceKey{}, func(k, d string) { s.debug.addTask(scope, k, d, runID, requestID, currentTask(ctx)) })
}

type InferenceMetrics struct {
	FinishReason     string `json:"finishReason"`
	VisibleBytes     int    `json:"visibleBytes"`
	ReasoningBytes   int    `json:"reasoningBytes"`
	HasFirstDelta    bool   `json:"hasFirstDelta"`
	FirstDeltaMS     int64  `json:"firstDeltaMs"`
	UsageReported    bool   `json:"usageReported"`
	PromptTokens     int    `json:"promptTokens"`
	CompletionTokens int    `json:"completionTokens"`
	TotalTokens      int    `json:"totalTokens"`
}
type metricsKey struct{}
type metricsCollector struct {
	start  time.Time
	value  InferenceMetrics
	update func(InferenceMetrics)
}

func collectMetrics(ctx context.Context, start time.Time) (context.Context, *metricsCollector) {
	m := &metricsCollector{start: start}
	return context.WithValue(ctx, metricsKey{}, m), m
}
func updateMetrics(ctx context.Context, visible, reasoning int) {
	if m, ok := ctx.Value(metricsKey{}).(*metricsCollector); ok {
		m.value.VisibleBytes = visible
		m.value.ReasoningBytes = reasoning
		if m.update != nil {
			m.update(m.value)
		}
	}
}
func recordFirstDelta(ctx context.Context) {
	if m, ok := ctx.Value(metricsKey{}).(*metricsCollector); ok && !m.value.HasFirstDelta {
		m.value.HasFirstDelta = true
		m.value.FirstDeltaMS = time.Since(m.start).Milliseconds()
		if m.update != nil {
			m.update(m.value)
		}
		trace(ctx, "stream", fmt.Sprintf("first_delta_ms=%d", m.value.FirstDeltaMS))
	}
}
func recordUsage(ctx context.Context, u *completionUsage) {
	if m, ok := ctx.Value(metricsKey{}).(*metricsCollector); ok && u != nil {
		m.value.UsageReported = true
		m.value.PromptTokens = u.Prompt
		m.value.CompletionTokens = u.Completion
		m.value.TotalTokens = u.Total
		if m.update != nil {
			m.update(m.value)
		}
	}
}

type completionUsage struct {
	Prompt     int `json:"prompt_tokens"`
	Completion int `json:"completion_tokens"`
	Total      int `json:"total_tokens"`
}

// Normalize the common chat-completions, Responses and Messages usage shapes.
func (u *completionUsage) UnmarshalJSON(data []byte) error {
	var v struct {
		Prompt     *int `json:"prompt_tokens"`
		Completion *int `json:"completion_tokens"`
		Input      *int `json:"input_tokens"`
		Output     *int `json:"output_tokens"`
		Total      *int `json:"total_tokens"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	if v.Prompt == nil {
		v.Prompt = v.Input
	}
	if v.Completion == nil {
		v.Completion = v.Output
	}
	if v.Prompt != nil {
		u.Prompt = *v.Prompt
	}
	if v.Completion != nil {
		u.Completion = *v.Completion
	}
	u.Total = u.Prompt + u.Completion
	if v.Total != nil {
		u.Total = *v.Total
	}
	if u.Prompt < 0 || u.Completion < 0 || u.Total < 0 || u.Total > 1_000_000_000 || u.Prompt > 1_000_000_000 || u.Completion > 1_000_000_000 {
		return errors.New("invalid token usage")
	}
	return nil
}
func failureClass(err error) string {
	if err == nil {
		return "none"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "deadline"
	}
	var auth *codexAuthError
	if errors.As(err, &auth) {
		return auth.kind
	}
	if kind := providerFailureKind(err); kind != "" {
		return kind
	}
	if canRetry(err) {
		return "retryable"
	}
	s := err.Error()
	switch {
	case strings.HasPrefix(s, "HTTP 401"), strings.HasPrefix(s, "HTTP 403"):
		return "authentication"
	case strings.Contains(s, "Codex"):
		return "cli"
	default:
		return "request_or_response_error"
	}
}

type retryError struct{ message string }

func (e *retryError) Error() string { return e.message }
func canRetry(err error) bool       { var e *retryError; return errors.As(err, &e) }
func checkAnswer(ctx context.Context, text, reason string, reasoning int, usage *completionUsage) error {
	// Never log arbitrary provider-supplied strings.
	switch reason {
	case "stop", "length", "max_tokens", "end_turn", "stop_sequence", "tool_calls", "content_filter", "":
	default:
		reason = "other"
	}
	if m, ok := ctx.Value(metricsKey{}).(*metricsCollector); ok {
		m.value.FinishReason = reason
		m.value.VisibleBytes = len(text)
		m.value.ReasoningBytes = reasoning
	}
	recordUsage(ctx, usage)
	if usage != nil {
		trace(ctx, "completion", fmt.Sprintf("finish=%q visible_bytes=%d reasoning_bytes=%d prompt_tokens=%d completion_tokens=%d total_tokens=%d", reason, len(text), reasoning, usage.Prompt, usage.Completion, usage.Total))
	} else {
		trace(ctx, "completion", fmt.Sprintf("finish=%q visible_bytes=%d reasoning_bytes=%d usage=unavailable", reason, len(text), reasoning))
	}
	if reason == "length" || reason == "max_tokens" {
		return &retryError{"output token limit reached before a complete answer; increase budget or request a shorter answer"}
	}
	if reason == "tool_calls" || reason == "content_filter" {
		return errors.New("provider stopped without an ordinary text answer")
	}
	if strings.TrimSpace(text) == "" {
		return &retryError{"model returned no final answer text; reasoning may have consumed the budget"}
	}
	return nil
}
