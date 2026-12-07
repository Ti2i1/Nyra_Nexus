package core

import (
	"errors"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

type SourceEntry struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}
type SourceCatalog struct {
	Files   []SourceEntry `json:"files"`
	Limited bool          `json:"limited"`
}

// Discover filenames locally only. An explicit selection and existing data
// egress approval are still necessary before contents are snapshotted.
func catalogSource(root string) (SourceCatalog, error) {
	out := SourceCatalog{Files: []SourceEntry{}}
	canonical, e := filepath.EvalSymlinks(root)
	if e != nil || canonical != root {
		return out, errors.New("project folder changed; register again")
	}
	count := 0
	e = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err
			}
			return nil
		}
		count++
		if count > 5000 || len(out.Files) >= 256 {
			out.Limited = true
			return filepath.SkipAll
		}
		if path == root {
			return nil
		}
		name := strings.ToLower(d.Name())
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			switch name {
			case "node_modules", "vendor", "dist", "build", "target", "releases", "__pycache__", "venv", "models", "secrets", "credentials", "cache", "backups":
				return filepath.SkipDir
			}
			if strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if !safeProposalPath(rel) || !approvedSourceName(rel) || name == "package-lock.json" || name == "pnpm-lock.yaml" || name == "yarn.lock" {
			return nil
		}
		resolved, e := filepath.EvalSymlinks(path)
		if e != nil || resolved != path {
			return nil
		}
		info, e := d.Info()
		if e != nil || !info.Mode().IsRegular() || info.Size() > 262144 {
			return nil
		}
		out.Files = append(out.Files, SourceEntry{rel, info.Size()})
		return nil
	})
	sort.Slice(out.Files, func(i, j int) bool {
		a, b := out.Files[i], out.Files[j]
		if evidenceRank(a.Path) != evidenceRank(b.Path) {
			return evidenceRank(a.Path) < evidenceRank(b.Path)
		}
		return a.Path < b.Path
	})
	return out, e
}
func (s *Store) SourceCatalog(projectID string) (SourceCatalog, error) {
	var root string
	if len(projectID) != 32 || s.db.QueryRow("SELECT root FROM projects WHERE id=?", projectID).Scan(&root) != nil {
		return SourceCatalog{}, errors.New("select a registered project")
	}
	return catalogSource(root)
}
