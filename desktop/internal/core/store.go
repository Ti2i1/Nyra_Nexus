package core

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

const SchemaVersion = 5
const pageSize = 50

type Project struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Root      string `json:"root"`
	CreatedAt string `json:"createdAt"`
}

type Event struct {
	Sequence  int64  `json:"sequence"`
	Kind      string `json:"kind"`
	ProjectID string `json:"projectId"`
	Time      string `json:"time"`
}

type Store struct {
	db              *sql.DB
	lock            *os.File
	chat            chatRuntime
	team            teamRuntime
	meter           systemMeter
	debug           debugLog
	providerMonitor providerMonitor
}

// Open keeps the native registry separate from the legacy project and task files.
func Open(root string) (*Store, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	lock, err := lockRegistry(root)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "registry.sqlite3"))
	if err != nil {
		lock.Close()
		return nil, err
	}
	store := &Store{db: db, lock: lock}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA busy_timeout = 3000; PRAGMA foreign_keys = ON"); err != nil {
		store.Close()
		return nil, err
	}
	if err := migrate(db, root); err != nil {
		store.Close()
		return nil, err
	}
	return store, nil
}

func migrate(db *sql.DB, root string) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == SchemaVersion {
		return nil
	}
	if version < 0 || version > SchemaVersion {
		return fmt.Errorf("registry schema %d is unsupported", version)
	}
	if version > 0 {
		backups := filepath.Join(root, "backups")
		if err := os.MkdirAll(backups, 0700); err != nil {
			return err
		}
		backup := filepath.Join(backups, fmt.Sprintf("registry-v%d-%d.sqlite3", version, time.Now().UnixNano()))
		if _, err := db.Exec("VACUUM INTO ?", backup); err != nil {
			return fmt.Errorf("registry backup: %w", err)
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for version < SchemaVersion {
		if _, err := tx.Exec(registryMigrations[version]); err != nil {
			return err
		}
		version++
	}
	return tx.Commit()
}

var registryMigrations = [...]string{
	`CREATE TABLE projects (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, root TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL
	);
	CREATE TABLE events (
		sequence INTEGER PRIMARY KEY AUTOINCREMENT, kind TEXT NOT NULL,
		project_id TEXT NOT NULL REFERENCES projects(id), time TEXT NOT NULL
	);
	PRAGMA user_version = 1;`,
	`CREATE TABLE providers (
		id TEXT PRIMARY KEY, name TEXT NOT NULL, endpoint TEXT NOT NULL, model TEXT NOT NULL,
		enabled INTEGER NOT NULL CHECK(enabled IN (0,1))
	);
	PRAGMA user_version = 2;`,
	`CREATE TABLE teams (id TEXT PRIMARY KEY, name TEXT NOT NULL, spec TEXT NOT NULL);
 CREATE TABLE team_runs (id TEXT PRIMARY KEY, created_at TEXT NOT NULL, snapshot TEXT NOT NULL);
 PRAGMA user_version = 3;`,
	`CREATE TABLE provider_secrets (id TEXT PRIMARY KEY REFERENCES providers(id) ON DELETE CASCADE, endpoint TEXT NOT NULL, cipher BLOB NOT NULL);
 ALTER TABLE providers ADD COLUMN thinking TEXT NOT NULL DEFAULT '';
 ALTER TABLE providers ADD COLUMN report_usage INTEGER NOT NULL DEFAULT 0 CHECK(report_usage IN (0,1));
 ALTER TABLE providers ADD COLUMN timeout_seconds INTEGER NOT NULL DEFAULT 600;
 PRAGMA user_version = 4;`,
	`CREATE TABLE task_checkpoints (run_id TEXT PRIMARY KEY REFERENCES team_runs(id) ON DELETE CASCADE, data TEXT NOT NULL);
 PRAGMA user_version = 5;`,
}

func (s *Store) Close() error {
	s.closeChat()
	s.closeTeam()
	return errors.Join(s.db.Close(), s.lock.Close())
}

func (s *Store) Projects(after string) ([]Project, error) {
	rows, err := s.db.Query(
		"SELECT id, name, root, created_at FROM projects WHERE id > ? ORDER BY id LIMIT ?", after, pageSize,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Project, 0)
	for rows.Next() {
		var item Project
		if err := rows.Scan(&item.ID, &item.Name, &item.Root, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Events(after int64) ([]Event, error) {
	rows, err := s.db.Query(
		"SELECT sequence, kind, project_id, time FROM events WHERE sequence > ? ORDER BY sequence LIMIT ?",
		after, pageSize,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Event, 0)
	for rows.Next() {
		var item Event
		if err := rows.Scan(&item.Sequence, &item.Kind, &item.ProjectID, &item.Time); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Register(name, path string) (Project, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 90 || strings.ContainsFunc(name, unicode.IsControl) {
		return Project{}, errors.New("enter a project name of up to 90 characters")
	}
	root, err := repositoryRoot(path)
	if err != nil {
		return Project{}, err
	}
	return s.registerRoot(name, root)
}
func (s *Store) registerRoot(name, root string) (Project, error) {
	name = strings.TrimSpace(name)
	if !boundedText(name, 90) {
		return Project{}, errors.New("enter a project name of up to 90 characters")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Project{}, err
	}
	defer tx.Rollback()
	item := Project{
		ID: newID(), Name: name, Root: root, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}
	result, err := tx.Exec(
		"INSERT INTO projects(id,name,root,created_at) VALUES(?,?,?,?) ON CONFLICT(root) DO NOTHING",
		item.ID, item.Name, item.Root, item.CreatedAt,
	)
	if err != nil {
		return Project{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return Project{}, err
	}
	if count == 0 {
		err = tx.QueryRow("SELECT id,name,root,created_at FROM projects WHERE root = ?", root).
			Scan(&item.ID, &item.Name, &item.Root, &item.CreatedAt)
	} else {
		_, err = tx.Exec("INSERT INTO events(kind,project_id,time) VALUES(?,?,?)",
			"project.registered", item.ID, item.CreatedAt,
		)
	}
	if err != nil {
		return Project{}, err
	}
	return item, tx.Commit()
}

func newID() string {
	var id [16]byte
	rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

func repositoryRoot(path string) (string, error) {
	invalid := errors.New("choose the absolute path to the top level of a local Git working tree")
	if !filepath.IsAbs(path) || len(path) > 4096 || strings.ContainsFunc(path, unicode.IsControl) {
		return "", invalid
	}
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", invalid
	}
	dir, err := os.Stat(path)
	if err != nil || !dir.IsDir() {
		return "", invalid
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel")
	cmd.Dir = path
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(entry), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_TERMINAL_PROMPT=0")
	output, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("install Git and make it available on PATH")
	}
	if err != nil {
		return "", invalid
	}
	root, err := filepath.EvalSymlinks(strings.TrimRight(string(output), "\r\n"))
	if err != nil {
		return "", invalid
	}
	rootInfo, err := os.Stat(root)
	if err != nil || !os.SameFile(dir, rootInfo) {
		return "", invalid
	}
	return root, nil
}
