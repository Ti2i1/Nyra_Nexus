package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

type ProviderCredential struct {
	ID  string `json:"id"`
	Key string `json:"key"`
}
type DiscoveryParams struct {
	Endpoint string `json:"endpoint"`
	Key      string `json:"key"`
	ID       string `json:"id"`
}
type sessionCredential struct{ endpoint, key string }
type chatRuntime struct {
	mu          sync.Mutex
	credentials map[string]sessionCredential
	job         ChatState
	cancel      context.CancelFunc
	closed      bool
}

func (s *Store) provider(id string) (Provider, error) {
	var p Provider
	err := s.db.QueryRow("SELECT id,name,endpoint,model,enabled,thinking,report_usage,timeout_seconds FROM providers WHERE id=?", id).Scan(&p.ID, &p.Name, &p.Endpoint, &p.Model, &p.Enabled, &p.Thinking, &p.ReportUsage, &p.TimeoutSeconds)
	if errors.Is(err, sql.ErrNoRows) {
		return p, errors.New("provider profile no longer exists")
	}
	if err != nil {
		return p, errors.New("could not read provider profile")
	}
	return p, nil
}
func (s *Store) SetCredential(p ProviderCredential) error {
	return s.configureCredential(CredentialSettings{ID: p.ID, Key: p.Key, Remember: false})
}
func (s *Store) setSessionCredential(p ProviderCredential) error {
	if len(p.ID) != 32 || !validKey(p.Key) {
		return errors.New("invalid API key or provider ID")
	}
	provider, err := s.provider(p.ID)
	if err != nil {
		return err
	}
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	if s.chat.credentials == nil {
		s.chat.credentials = make(map[string]sessionCredential)
	}
	if p.Key == "" {
		delete(s.chat.credentials, p.ID)
	} else {
		s.chat.credentials[p.ID] = sessionCredential{provider.Endpoint, p.Key}
	}
	return nil
}
func (s *Store) keyFor(id, endpoint string) string {
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	if c, ok := s.chat.credentials[id]; ok && c.endpoint == endpoint {
		return c.key
	}
	if persistentCredentials {
		var cipher []byte
		if s.db.QueryRow("SELECT cipher FROM provider_secrets WHERE id=? AND endpoint=?", id, endpoint).Scan(&cipher) == nil {
			if plain, e := cryptCredential(cipher, []byte(id+"|"+endpoint), false); e == nil && validKey(string(plain)) {
				return string(plain)
			}
		}
	}
	return ""
}
func (s *Store) forgetCredential(id string) {
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	delete(s.chat.credentials, id)
}
func (s *Store) Discover(p DiscoveryParams) (ProviderCheck, error) {
	endpoint, err := approvedEndpoint(p.Endpoint)
	if err != nil {
		return ProviderCheck{}, err
	}
	if !validKey(p.Key) {
		return ProviderCheck{}, errors.New("invalid API key")
	}
	key := p.Key
	if key == "" {
		key = s.keyFor(p.ID, endpoint)
	}
	record := func(out ProviderCheck, e error, start time.Time) {
		if len(p.ID) == 32 && p.Key == "" {
			if saved, err := s.provider(p.ID); err == nil && saved.Endpoint == endpoint {
				s.providerMonitor.record(saved, out, e, time.Since(start))
			}
		}
	}
	if endpoint == "codex://local" {
		start := time.Now()
		ctx := s.tracedRequest(context.Background(), "discovery", "", newID())
		trace(ctx, "request", "Codex login status (no model call)")
		out, e := checkCodex(ctx)
		trace(ctx, "finished", fmt.Sprintf("success=%t elapsed_ms=%d error_class=%s", e == nil, time.Since(start).Milliseconds(), failureClass(e)))
		record(out, e, start)
		return out, e
	}
	start := time.Now()
	ctx := s.tracedRequest(context.Background(), "discovery", "", newID())
	trace(ctx, "request", "model discovery")
	out, e := checkProviderTraced(ctx, endpoint, key)
	record(out, e, start)
	trace(ctx, "finished", fmt.Sprintf("success=%t elapsed_ms=%d error_class=%s", e == nil, time.Since(start).Milliseconds(), failureClass(e)))
	return out, e
}
func (s *Store) StartChat(p ChatParams) (ChatState, error) {
	if err := validateChat(p); err != nil {
		return ChatState{}, err
	}
	provider, err := s.provider(p.ProviderID)
	if err != nil {
		return ChatState{}, err
	}
	if !provider.Enabled {
		return ChatState{}, errors.New("enable this provider first")
	}
	endpoint, err := loopbackEndpoint(provider.Endpoint)
	if err != nil {
		return ChatState{}, err
	}
	key := s.keyFor(provider.ID, endpoint)
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	if s.chat.closed || s.chat.job.Status == "running" || s.teamBusy() {
		return ChatState{}, errors.New("a model request is already running or the core is closing")
	}
	ctx, cancel := context.WithTimeout(context.Background(), providerTimeout(provider))
	job := ChatState{ID: newID(), Status: "running"}
	s.chat.job = job
	s.chat.cancel = cancel
	go func() {
		defer cancel()
		start := time.Now()
		doneProvider := s.providerMonitor.begin(provider)
		ctx = s.tracedRequest(ctx, "chat", job.ID, newID())
		ctx, stats := collectMetrics(ctx, start)
		stats.update = func(m InferenceMetrics) {
			s.chat.mu.Lock()
			defer s.chat.mu.Unlock()
			if s.chat.job.ID == job.ID {
				s.chat.job.Metrics = m
			}
		}
		trace(ctx, "request", fmt.Sprintf("output_limit=%d stream=true", p.MaxTokens))
		text, err := completeChat(ctx, endpoint, provider.Model, key, p.Messages, p.MaxTokens, provider, func(partial string) {
			s.chat.mu.Lock()
			defer s.chat.mu.Unlock()
			if s.chat.job.ID == job.ID {
				s.chat.job.Content = redactKeys(partial, []string{key}, true)
			}
		})
		doneProvider(err, time.Since(start))
		trace(ctx, "finished", fmt.Sprintf("elapsed_ms=%d success=%t error_class=%s", time.Since(start).Milliseconds(), err == nil, failureClass(err)))
		s.chat.mu.Lock()
		defer s.chat.mu.Unlock()
		if s.chat.job.ID != job.ID {
			return
		}
		s.chat.job.DurationMS = time.Since(start).Milliseconds()
		s.chat.job.Metrics = stats.value
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			s.chat.job.Status = "cancelled"
		case err != nil:
			s.chat.job.Status = "failed"
			s.chat.job.Error = err.Error()
		default:
			s.chat.job.Status = "completed"
			s.chat.job.Content = redactKeys(text, []string{key}, false)
		}
		s.chat.cancel = nil
	}()
	return job, nil
}
func (s *Store) ChatStatus(id string) (ChatState, error) {
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	if id == "" || s.chat.job.ID != id {
		return ChatState{}, errors.New("chat request no longer exists")
	}
	return s.chat.job, nil
}
func (s *Store) CancelChat(id string) error {
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	if id == "" || s.chat.job.ID != id {
		return errors.New("chat request no longer exists")
	}
	if s.chat.cancel != nil {
		s.chat.cancel()
	}
	return nil
}
func (s *Store) closeChat() {
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	s.chat.closed = true
	if s.chat.cancel != nil {
		s.chat.cancel()
	}
	s.chat.credentials = nil
}
