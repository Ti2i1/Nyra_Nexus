package core

import (
	"errors"
	"strings"
)

// Never surface arbitrary provider error text: it can contain prompts or secrets.
type providerFailure struct{ kind, message string }

func (e *providerFailure) Error() string { return e.message }
func providerFailureKind(err error) string {
	var e *providerFailure
	if errors.As(err, &e) {
		return e.kind
	}
	return ""
}
func classifiedProviderError(text string) *providerFailure {
	s := strings.ToLower(text)
	for _, marker := range []string{"usage_limit_reached", "usage_limit_exceeded", "insufficient_quota", "you've hit your usage limit", "you have hit your usage limit", "you have reached your usage limit", "usage limit has been reached", "usage limit reached"} {
		if strings.Contains(s, marker) {
			return &providerFailure{"provider_quota", "Provider reports its usage quota is exhausted; use an already approved alternative or resume when quota resets"}
		}
	}
	for _, marker := range []string{"rate_limit_exceeded", "rate_limit_error", "too many requests"} {
		if strings.Contains(s, marker) {
			return &providerFailure{"provider_rate_limit", "Provider reports a rate limit; pause this provider and resume later"}
		}
	}
	return nil
}
func codexExitFailure(code int, parseErr, waitErr error, stderr string) error {
	if parseErr == nil && waitErr == nil {
		return nil
	}
	kind := providerFailureKind(parseErr)
	// A specific parser safety rejection must not be hidden by an exit status.
	if parseErr != nil && kind == "" {
		return parseErr
	}
	if kind == "provider_quota" || kind == "provider_rate_limit" {
		return parseErr
	}
	if e := classifiedProviderError(stderr); e != nil {
		return e
	}
	if uint32(code) == 0xc000013a {
		return &providerFailure{"cli_interrupted", "Codex process interrupted (Windows 0xC000013A); quota exhaustion not confirmed"}
	}
	if parseErr != nil {
		return parseErr
	}
	return &providerFailure{"cli_exit", "Codex exited unsuccessfully; check provider status and CLI diagnostics"}
}

// A provider that explicitly reports a quota, or whose CLI unexpectedly exits,
// is paused for this run. No retry through a second profile of the same lane.
func pauseProviderForRun(err error) bool {
	switch providerFailureKind(err) {
	case "provider_quota", "provider_rate_limit", "cli_interrupted", "cli_incomplete", "cli_exit", "cli_failed_turn":
		return true
	}
	return false
}
