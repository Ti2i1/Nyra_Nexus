package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type TeamSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Store) Teams() ([]TeamSummary, error) {
	rows, err := s.db.Query("SELECT id,name FROM teams ORDER BY name,id LIMIT 100")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TeamSummary{}
	for rows.Next() {
		var t TeamSummary
		if err = rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (s *Store) SaveTeam(t TeamSpec) (TeamSpec, error) {
	if err := validateTeam(t); err != nil {
		return t, err
	}
	for _, a := range t.Agents {
		if _, err := s.provider(a.ProviderID); err != nil {
			return t, err
		}
	}
	if t.ID == "" {
		var count int
		if err := s.db.QueryRow("SELECT COUNT(*) FROM teams").Scan(&count); err != nil {
			return t, err
		}
		if count >= 100 {
			return t, errors.New("team limit reached")
		}
		t.ID = newID()
		data, _ := json.Marshal(t)
		_, err := s.db.Exec("INSERT INTO teams(id,name,spec) VALUES(?,?,?)", t.ID, t.Name, string(data))
		return t, err
	}
	if len(t.ID) != 32 {
		return t, errors.New("invalid team ID")
	}
	data, _ := json.Marshal(t)
	res, err := s.db.Exec("UPDATE teams SET name=?,spec=? WHERE id=?", t.Name, string(data), t.ID)
	if err != nil {
		return t, err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return t, errors.New("team no longer exists")
	}
	return t, nil
}
func (s *Store) RemoveTeam(id string) error {
	_, err := s.db.Exec("DELETE FROM teams WHERE id=?", id)
	return err
}
func (s *Store) teamSpec(id string) (TeamSpec, error) {
	var t TeamSpec
	var data string
	err := s.db.QueryRow("SELECT spec FROM teams WHERE id=?", id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return t, errors.New("team no longer exists")
	}
	if err != nil {
		return t, err
	}
	err = json.Unmarshal([]byte(data), &t)
	return t, err
}

type RunSummary struct {
	ID        string `json:"id"`
	TeamName  string `json:"teamName"`
	ProjectID string `json:"projectId"`
	Goal      string `json:"goal"`
	Status    string `json:"status"`
	StartedAt string `json:"startedAt"`
}

func summarizeRun(v TeamRun) RunSummary {
	return RunSummary{v.ID, v.TeamName, v.ProjectID, clipped(v.Goal, 200), v.Status, v.StartedAt}
}
func (s *Store) RunHistory() ([]RunSummary, error) {
	live := s.team.snapshot()
	rows, err := s.db.Query("SELECT snapshot FROM team_runs ORDER BY created_at DESC LIMIT 30")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RunSummary{}
	for rows.Next() {
		var raw string
		var v TeamRun
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &v); err != nil {
			return nil, err
		}
		if v.ID == live.ID {
			v = live
		} else {
			v = markInterrupted(v)
		}
		out = append(out, summarizeRun(v))
	}
	return out, rows.Err()
}
func markInterrupted(v TeamRun) TeamRun {
	if v.Status == "running" {
		v.Status = "interrupted"
		v.Error = "Core restarted; this run was not resumed."
		for i := range v.Agents {
			if v.Agents[i].Status == "running" || v.Agents[i].Status == "queued" || v.Agents[i].Status == "retrying" {
				v.Agents[i].Status = "not run"
			}
		}
	}
	return v
}
func (s *Store) GetTeamRun(id string) (TeamRun, error) {
	if len(id) != 32 {
		return TeamRun{}, errors.New("invalid run ID")
	}
	v := s.team.snapshot()
	if v.ID == id {
		return v, nil
	}
	var raw string
	err := s.db.QueryRow("SELECT snapshot FROM team_runs WHERE id=?", id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return TeamRun{}, errors.New("run not found")
	}
	if err != nil {
		return TeamRun{}, err
	}
	err = json.Unmarshal([]byte(raw), &v)
	return markInterrupted(v), err
}
func (s *Store) TeamStatus() (TeamRun, error) {
	v := s.team.snapshot()
	if v.ID != "" {
		return v, nil
	}
	var raw string
	err := s.db.QueryRow("SELECT snapshot FROM team_runs ORDER BY created_at DESC LIMIT 1").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	err = json.Unmarshal([]byte(raw), &v)
	return markInterrupted(v), err
}
func (s *Store) StartTeam(p TeamRunParams) (TeamRun, error) {
	if len(p.TeamID) != 32 || len(p.ProjectID) != 32 || strings.TrimSpace(p.Goal) == "" || len(p.Goal) > 4000 || len(p.Context) > 6000 {
		return TeamRun{}, errors.New("select a team and project, and enter a bounded goal/context")
	}
	if !p.ApproveEgress {
		return TeamRun{}, errors.New("approve sending the entered goal/context and agent responses to the selected endpoints; loopback gateways may forward requests")
	}
	var projectName, projectRoot string
	if err := s.db.QueryRow("SELECT name,root FROM projects WHERE id=?", p.ProjectID).Scan(&projectName, &projectRoot); err != nil {
		return TeamRun{}, errors.New("project not registered")
	}
	spec, err := s.teamSpec(p.TeamID)
	if err != nil {
		return TeamRun{}, err
	}
	if err = validateTeam(spec); err != nil {
		return TeamRun{}, err
	}
	var tools *projectTools
	if len(p.ApprovedFiles) > 0 {
		if spec.ToolCalls == 0 {
			return TeamRun{}, errors.New("enable a read-tool budget before selecting project files")
		}
		tools, err = snapshotProjectFiles(projectRoot, p.ApprovedFiles)
		if err != nil {
			return TeamRun{}, err
		}
	}
	providers := []Provider{}
	keys := []string{}
	views := []AgentView{}
	for i, a := range spec.Agents {
		v, e := s.provider(a.ProviderID)
		if e != nil || !v.Enabled {
			return TeamRun{}, errors.New("all agents need enabled provider profiles")
		}
		if _, e = approvedEndpoint(v.Endpoint); e != nil {
			return TeamRun{}, e
		}
		if v.Endpoint == "codex://local" && !p.ApproveCLI {
			return TeamRun{}, errors.New("explicit Codex CLI approval is required; usage and read-only sandbox limitations apply")
		}
		key := s.keyFor(v.ID, v.Endpoint)
		if isRemote(v.Endpoint) && key == "" {
			return TeamRun{}, errors.New("remote provider requires an API key")
		}
		providers = append(providers, v)
		keys = append(keys, key)
		role := a.Role
		if i == 0 {
			role = "Lead"
		} else if role == "" {
			role = "Auto"
		}
		views = append(views, AgentView{Name: a.Name, Provider: v.Name, Model: v.Model, Role: role, Status: "queued"})
	}
	s.chat.mu.Lock()
	defer s.chat.mu.Unlock()
	s.team.mu.Lock()
	defer s.team.mu.Unlock()
	if s.chat.closed || s.chat.job.Status == "running" || s.team.run.Status == "running" || s.team.done != nil {
		return TeamRun{}, errors.New("another inference run is active or finishing")
	}
	redact := func(text string) string { return redactKeys(text, keys, false) }
	maxCalls := 0
	for i, p := range providers {
		phases := spec.Rounds
		if i == 0 {
			phases = 2
		}
		perPhase := 1
		if strings.HasPrefix(p.Endpoint, "http://") {
			perPhase += spec.Retries
		}
		if tools != nil {
			perPhase += spec.ToolCalls
		}
		maxCalls += phases * perPhase
	}
	v := TeamRun{ID: newID(), TeamName: spec.Name, ProjectID: p.ProjectID, Goal: redact(p.Goal), Status: "running", StartedAt: time.Now().UTC().Format(time.RFC3339Nano), Agents: views, Events: []TeamEvent{}, MaxCalls: maxCalls, MaxTokens: spec.MaxTokens}
	raw, _ := json.Marshal(v)
	if _, err = s.db.Exec("INSERT INTO team_runs(id,created_at,snapshot) VALUES(?,?,?)", v.ID, v.StartedAt, string(raw)); err != nil {
		return TeamRun{}, err
	}
	maxTimeout := time.Duration(0)
	for _, p := range providers {
		if t := providerTimeout(p); t > maxTimeout {
			maxTimeout = t
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(v.MaxCalls)*maxTimeout+time.Minute)
	ctx = s.tracedRequest(ctx, "team", v.ID, "")
	trace(ctx, "run.started", fmt.Sprintf("agents=%d rounds=%d max_calls=%d output_limit=%d approved_files=%d", len(spec.Agents), spec.Rounds, maxCalls, spec.MaxTokens, len(p.ApprovedFiles)))
	s.team.run = v
	// The initial IPC response must not share mutable backing arrays with the run.
	v.Agents = append([]AgentView(nil), v.Agents...)
	s.team.cancel = cancel
	done := make(chan struct{})
	s.team.done = done
	go func() {
		defer cancel()
		defer func() { s.team.mu.Lock(); s.team.done = nil; s.team.cancel = nil; close(done); s.team.mu.Unlock() }()
		s.team.perform(ctx, spec, p.Goal, "Project: "+projectName+"\n"+p.Context, func(parent context.Context, i int, prompt string, progress func(string)) (string, error) {
			callCtx, stop := context.WithTimeout(parent, providerTimeout(providers[i]))
			defer stop()
			callCtx = s.tracedRequest(callCtx, fmt.Sprintf("agent-%d", i), v.ID, newID())
			start := time.Now()
			callCtx, stats := collectMetrics(callCtx, start)
			stats.update = func(m InferenceMetrics) { s.team.mu.Lock(); s.team.run.Agents[i].Metrics = m; s.team.mu.Unlock() }
			trace(callCtx, "request", fmt.Sprintf("output_limit=%d", spec.MaxTokens))
			text, e := teamCompletion(callCtx, providers[i], keys[i], redact(prompt), spec.MaxTokens, func(text string) { progress(redactKeys(text, keys, true)) }, redact)
			trace(callCtx, "finished", fmt.Sprintf("elapsed_ms=%d success=%t error_class=%s", time.Since(start).Milliseconds(), e == nil, failureClass(e)))
			s.team.mu.Lock()
			s.team.run.Agents[i].Metrics = stats.value
			if stats.value.UsageReported {
				s.team.run.UsageCalls++
				s.team.run.ReportedTokens += int64(stats.value.TotalTokens)
			}
			s.team.mu.Unlock()
			if e != nil && strings.HasPrefix(providers[i].Endpoint, "http://") && errors.Is(callCtx.Err(), context.DeadlineExceeded) && parent.Err() == nil {
				return "", &retryError{"local request timed out; retry within approved budget"}
			}
			if e != nil && !strings.HasPrefix(providers[i].Endpoint, "http://") {
				return "", errors.New(e.Error())
			}
			return text, e
		}, func() { s.persistTeamSnapshot() }, tools)
		s.persistTeamSnapshot()
		final := s.team.snapshot()
		trace(ctx, "run.finished", fmt.Sprintf("status=%s calls=%d tool_actions=%d failed_phases=%d usage_calls=%d reported_tokens=%d", final.Status, final.Calls, final.ToolActions, final.FailedPhases, final.UsageCalls, final.ReportedTokens))
		_, _ = s.db.Exec("DELETE FROM team_runs WHERE id NOT IN (SELECT id FROM team_runs ORDER BY created_at DESC LIMIT 30)")
	}()
	return v, nil
}
func (s *Store) persistTeamSnapshot() {
	snapshot := s.team.snapshot()
	data, _ := json.Marshal(snapshot)
	if _, err := s.db.Exec("UPDATE team_runs SET snapshot=? WHERE id=?", string(data), snapshot.ID); err != nil {
		s.team.mu.Lock()
		s.team.run.Error = "Could not persist run snapshot"
		s.debug.addFor("storage", "snapshot.failed", "team run persistence failed", snapshot.ID, "")
		s.team.mu.Unlock()
	}
}

// Literal redaction, including a partial key suffix from streamed chunks. This
// cannot recognize transformed/encoded secrets supplied by a malicious provider.
func redactKeys(text string, keys []string, partial bool) string {
	if partial {
		cut := len(text)
		for _, k := range keys {
			if k == "" {
				continue
			}
			n := len(k) - 1
			if n > len(text) {
				n = len(text)
			}
			for ; n > 0; n-- {
				if strings.HasSuffix(text, k[:n]) {
					if len(text)-n < cut {
						cut = len(text) - n
					}
					break
				}
			}
		}
		text = text[:cut]
	}
	for _, k := range keys {
		if k != "" {
			text = strings.ReplaceAll(text, k, "[redacted]")
		}
	}
	return text
}

func (s *Store) CancelTeam() error {
	s.team.mu.Lock()
	defer s.team.mu.Unlock()
	if s.team.cancel != nil {
		s.team.cancel()
	}
	return nil
}
func (s *Store) closeTeam() {
	s.team.mu.Lock()
	if s.team.cancel != nil {
		s.team.cancel()
	}
	done := s.team.done
	s.team.mu.Unlock()
	if done != nil {
		<-done
	}
}
func (s *Store) teamBusy() bool {
	s.team.mu.Lock()
	defer s.team.mu.Unlock()
	return s.team.done != nil
}

// An explicit user action can initialize a NEW empty directory. Model output
// never reaches this method; no arbitrary commands, checkout or commits.
func (s *Store) CreateProject(name, path string) (Project, error) {
	if !filepath.IsAbs(path) || len(path) > 4096 || !boundedText(strings.TrimSpace(name), 90) {
		return Project{}, errors.New("enter a name and absolute new directory path")
	}
	path = filepath.Clean(path)
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return Project{}, errors.New("new project directory must not exist; use Register for an existing repository")
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return Project{}, errors.New("parent directory must exist")
	}
	path = filepath.Join(parent, filepath.Base(path))
	if err = os.Mkdir(path, 0700); err != nil {
		return Project{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-c", "init.templateDir=", "init", "--quiet", path)
	for _, e := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(e), "GIT_") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0")
	if err = cmd.Run(); err != nil {
		return Project{}, errors.New("git init failed; check Git installation and the new directory")
	}
	return s.Register(name, path)
}
