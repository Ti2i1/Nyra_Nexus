package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Provider struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Endpoint       string `json:"endpoint"`
	Model          string `json:"model"`
	Enabled        bool   `json:"enabled"`
	Thinking       string `json:"thinking"`
	ReportUsage    bool   `json:"reportUsage"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
}

type ProviderCheck struct {
	Models     []string `json:"models"`
	DurationMS int64    `json:"durationMs"`
}

func boundedText(value string, max int) bool {
	return value != "" && utf8.RuneCountInString(value) <= max && !strings.ContainsFunc(value, unicode.IsControl)
}

func (s *Store) Providers(after string) ([]Provider, error) {
	rows, err := s.db.Query(
		"SELECT id,name,endpoint,model,enabled,thinking,report_usage,timeout_seconds FROM providers WHERE id > ? ORDER BY id LIMIT ?", after, pageSize,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Provider, 0)
	for rows.Next() {
		var item Provider
		if err := rows.Scan(&item.ID, &item.Name, &item.Endpoint, &item.Model, &item.Enabled, &item.Thinking, &item.ReportUsage, &item.TimeoutSeconds); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) SaveProvider(item Provider) (Provider, error) {
	item.Name = strings.TrimSpace(item.Name)
	item.Model = strings.TrimSpace(item.Model)
	if !boundedText(item.Name, 90) || !boundedText(item.Model, 240) {
		return Provider{}, errors.New("enter a name and a model ID")
	}
	endpoint, err := approvedEndpoint(item.Endpoint)
	if err != nil {
		return Provider{}, err
	}
	item.Endpoint = endpoint
	if item.Thinking != "" && item.Thinking != "off" && item.Thinking != "on" {
		return Provider{}, errors.New("invalid thinking mode")
	}
	if !strings.HasPrefix(endpoint, "http://") && (item.Thinking != "" || item.ReportUsage) {
		return Provider{}, errors.New("local template/usage options require a loopback HTTP endpoint")
	}
	if item.TimeoutSeconds == 0 {
		item.TimeoutSeconds = 600
	}
	if item.TimeoutSeconds < 30 || item.TimeoutSeconds > 1800 {
		return Provider{}, errors.New("request timeout must be 30–1800 seconds")
	}
	if item.ID == "" {
		item.ID = newID()
		_, err = s.db.Exec("INSERT INTO providers(id,name,endpoint,model,enabled,thinking,report_usage,timeout_seconds) VALUES(?,?,?,?,?,?,?,?)",
			item.ID, item.Name, item.Endpoint, item.Model, item.Enabled, item.Thinking, item.ReportUsage, item.TimeoutSeconds)
		_, err = storageResult(nil, err)
		return item, err
	}
	previous, err := s.provider(item.ID)
	if err != nil {
		return Provider{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Provider{}, err
	}
	defer tx.Rollback()
	result, err := tx.Exec("UPDATE providers SET name=?,endpoint=?,model=?,enabled=?,thinking=?,report_usage=?,timeout_seconds=? WHERE id=?", item.Name, item.Endpoint, item.Model, item.Enabled, item.Thinking, item.ReportUsage, item.TimeoutSeconds, item.ID)
	if err := requireProvider(result, err); err != nil {
		return Provider{}, err
	}
	if previous.Endpoint != item.Endpoint {
		if _, err = tx.Exec("DELETE FROM provider_secrets WHERE id=?", item.ID); err != nil {
			return Provider{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Provider{}, err
	}
	if previous.Endpoint != item.Endpoint {
		s.forgetCredential(item.ID)
	}
	if previous.Endpoint != item.Endpoint || previous.Model != item.Model || previous.Enabled != item.Enabled {
		s.providerMonitor.invalidate(item.ID)
	}
	return item, nil
}

func (s *Store) RemoveProvider(id string) error {
	result, err := s.db.Exec("DELETE FROM providers WHERE id = ?", id)
	if err := requireProvider(result, err); err != nil {
		return err
	}
	s.forgetCredential(id)
	s.providerMonitor.invalidate(id)
	return nil
}

func requireProvider(result sql.Result, err error) error {
	if err != nil {
		_, err = storageResult(nil, err)
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		_, err = storageResult(nil, err)
		return err
	}
	if count != 1 {
		return errors.New("the provider profile no longer exists")
	}
	return nil
}

func loopbackEndpoint(raw string) (string, error) {
	invalid := errors.New("enter a loopback HTTP URL with a port and /v1, such as http://127.0.0.1:8080/v1")
	if !boundedText(raw, 300) {
		return "", invalid
	}
	endpoint, err := url.Parse(raw)
	if err != nil || endpoint.Scheme != "http" || endpoint.User != nil || endpoint.ForceQuery ||
		endpoint.RawQuery != "" || strings.Contains(raw, "#") || endpoint.RawPath != "" ||
		(endpoint.Path != "/v1" && endpoint.Path != "/v1/") {
		return "", invalid
	}
	host := endpoint.Hostname()
	if strings.EqualFold(host, "localhost") {
		host = "127.0.0.1"
	}
	address, err := netip.ParseAddr(host)
	if err != nil || !address.IsLoopback() || address.Zone() != "" {
		return "", invalid
	}
	port, err := strconv.Atoi(endpoint.Port())
	if err != nil || port < 1 || port > 65535 {
		return "", invalid
	}
	return "http://" + net.JoinHostPort(address.String(), strconv.Itoa(port)) + "/v1", nil
}

// CheckProvider fetches model metadata only. It never makes a generation request.
func CheckProvider(raw string) (ProviderCheck, error) {
	endpoint, err := loopbackEndpoint(raw)
	if err != nil {
		return ProviderCheck{}, err
	}
	return checkProvider(endpoint, "")
}

func checkProvider(endpoint, key string) (ProviderCheck, error) {
	return checkProviderTraced(context.Background(), endpoint, key)
}
func checkProviderTraced(ctx context.Context, endpoint, key string) (ProviderCheck, error) {
	if isRemote(endpoint) && key == "" {
		return ProviderCheck{}, errors.New("remote provider needs an API key")
	}
	client := localClient(4 * time.Second)
	defer client.CloseIdleConnections()
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/models", nil)
	if err != nil {
		return ProviderCheck{}, errors.New("invalid model endpoint")
	}
	providerAuth(req, endpoint, key)
	sentAt := time.Now()
	response, err := client.Do(req)
	if err != nil {
		return ProviderCheck{}, errors.New("could not connect to the loopback model endpoint")
	}
	defer response.Body.Close()
	trace(ctx, "http", fmt.Sprintf("status=%d headers_ms=%d", response.StatusCode, time.Since(sentAt).Milliseconds()))
	if response.StatusCode != http.StatusOK {
		return ProviderCheck{}, providerHTTPError(response.StatusCode)
	}
	const max = 64 * 1024
	data, err := io.ReadAll(io.LimitReader(response.Body, max+1))
	if err != nil || len(data) > max {
		return ProviderCheck{}, errors.New("model discovery response is unavailable or too large")
	}
	var body struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &body); err != nil || body.Data == nil {
		return ProviderCheck{}, errors.New("model discovery returned an invalid OpenAI-compatible response")
	}
	models := make([]string, 0, len(body.Data))
	seen := map[string]bool{}
	for _, model := range body.Data {
		if boundedText(model.ID, 240) && !seen[model.ID] {
			seen[model.ID] = true
			models = append(models, model.ID)
		}
	}
	return ProviderCheck{Models: models, DurationMS: time.Since(start).Milliseconds()}, nil
}
