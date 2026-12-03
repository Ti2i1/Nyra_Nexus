package core

import (
	"encoding/json"
	"errors"
	"fmt"
)

func hasUnfinishedTasks(ts []TaskRecord) bool {
	for _, t := range ts {
		if !taskResolved(t.Status) {
			return true
		}
	}
	return false
}
func validateTaskRecords(ts []TaskRecord, roster, limit int) error {
	if len(ts) > limit {
		return errors.New("saved task budget invalid")
	}
	for i, t := range ts {
		if t.ID != i+1 || t.Agent < 0 || t.Agent >= roster || t.Creator >= roster || t.Creator < -1 {
			return errors.New("saved task identity invalid")
		}
		for _, d := range t.Depends {
			if d < 1 || d >= t.ID {
				return errors.New("saved task dependency invalid")
			}
		}
		if !taskTerminal(t.Status) && t.Status != "running" && t.Status != "queued" {
			return errors.New("saved task status invalid")
		}
	}
	return nil
}
func (s *Store) insertTaskRun(v TeamRun, cp *TaskCheckpoint, prior TeamRun) error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	raw, e := json.Marshal(v)
	if e != nil {
		return e
	}
	data, e := json.Marshal(cp)
	if e != nil {
		return e
	}
	if prior.ID != "" {
		// Consume the old checkpoint atomically, so resuming repeatedly cannot reset the original call budget.
		res, e := tx.Exec("DELETE FROM task_checkpoints WHERE run_id=?", prior.ID)
		if e != nil {
			return e
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return errors.New("checkpoint already consumed")
		}
		prior.ResumeAvailable = false
		old, e := json.Marshal(prior)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("UPDATE team_runs SET snapshot=? WHERE id=?", string(old), prior.ID); e != nil {
			return e
		}
	}
	if _, e = tx.Exec("INSERT INTO team_runs(id,created_at,snapshot) VALUES(?,?,?)", v.ID, v.StartedAt, string(raw)); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO task_checkpoints(run_id,data) VALUES(?,?)", v.ID, string(data)); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) writeTaskCheckpoint(v TeamRun, raw string, cp *TaskCheckpoint) error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.Exec("UPDATE team_runs SET snapshot=? WHERE id=?", raw, v.ID); e != nil {
		return e
	}
	if v.ResumeAvailable {
		data, e := json.Marshal(cp)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("INSERT INTO task_checkpoints(run_id,data) VALUES(?,?) ON CONFLICT(run_id) DO UPDATE SET data=excluded.data", v.ID, string(data)); e != nil {
			return e
		}
	} else {
		if _, e = tx.Exec("DELETE FROM task_checkpoints WHERE run_id=?", v.ID); e != nil {
			return e
		}
	}
	return tx.Commit()
}
func (s *Store) loadTaskCheckpoint(id string) (TeamRun, *TaskCheckpoint, error) {
	if len(id) != 32 {
		return TeamRun{}, nil, errors.New("invalid checkpoint ID")
	}
	if s.teamBusy() {
		return TeamRun{}, nil, errors.New("stop the active run first")
	}
	var raw, blob string
	if e := s.db.QueryRow("SELECT r.snapshot,c.data FROM team_runs r JOIN task_checkpoints c ON c.run_id=r.id WHERE r.id=?", id).Scan(&raw, &blob); e != nil {
		return TeamRun{}, nil, errors.New("no resumable task checkpoint")
	}
	var v TeamRun
	var cp TaskCheckpoint
	if json.Unmarshal([]byte(raw), &v) != nil || json.Unmarshal([]byte(blob), &cp) != nil {
		return v, nil, errors.New("invalid task checkpoint")
	}
	v = markInterrupted(v)
	if !v.TaskMode || !v.ResumeAvailable || v.CheckpointError || v.Status == "completed" || v.Calls >= v.MaxCalls {
		return v, nil, errors.New("checkpoint not resumable or model-call allowance exhausted")
	}
	return v, &cp, nil
}
func (s *Store) ResumeInfo(id string) (ResumeInfo, error) {
	v, cp, e := s.loadTaskCheckpoint(id)
	if e != nil {
		return ResumeInfo{}, e
	}
	info := ResumeInfo{ID: id, Goal: cp.Params.Goal, Files: cp.Params.ApprovedFiles, RemainingCalls: v.MaxCalls - v.Calls, SandboxImage: cp.Params.SandboxImage, SandboxNetwork: cp.Params.SandboxNetwork}
	seen := map[string]bool{}
	for _, p := range cp.Providers {
		if !seen[p.Endpoint] {
			seen[p.Endpoint] = true
			info.Destinations = append(info.Destinations, p.Endpoint)
		}
		info.CLI = info.CLI || p.Endpoint == "codex://local"
	}
	return info, nil
}
func (s *Store) ResumeTeam(req ResumeRequest) (TeamRun, error) {
	v, cp, e := s.loadTaskCheckpoint(req.ID)
	if e != nil {
		return TeamRun{}, e
	}
	if !req.ApproveEgress {
		return TeamRun{}, errors.New("explicit approval required to resume data transfer")
	}
	if cp.Params.ProjectID != v.ProjectID {
		return TeamRun{}, fmt.Errorf("checkpoint project mismatch")
	}
	p := cp.Params
	p.ApproveEgress = req.ApproveEgress
	p.ApproveCLI = req.ApproveCLI
	return s.startTeam(p, cp, v)
}
