package core

import (
	"errors"
	"os"
	"path/filepath"
)

const workspaceByteLimit = 8 * 1024 * 1024

// A workspace authorizes the registered folder's eligible source text at once.
// This is an immutable starting snapshot plus the existing shared candidate,
// not arbitrary host access. No links, credentials or binaries are opened.
func emptyProjectSnapshot(root string) (*projectTools, error) {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil || resolved != root || !filepath.IsAbs(root) {
		return nil, errors.New("project folder changed; register again")
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return nil, errors.New("registered project is not a directory")
	}
	return &projectTools{files: map[string]string{}, root: root}, nil
}

func snapshotWorkspace(root string) (*projectTools, bool, error) {
	tools, err := emptyProjectSnapshot(root)
	if err != nil {
		return nil, false, err
	}
	catalog, err := catalogSource(root)
	if err != nil {
		return nil, false, err
	}
	limited := catalog.Limited
	total := 0
	for _, entry := range catalog.Files {
		if int64(total)+entry.Bytes > workspaceByteLimit {
			limited = true
			continue
		}
		one, err := snapshotProjectFiles(root, []string{entry.Path})
		if err != nil {
			limited = true
			continue
		}
		content := one.files[entry.Path]
		if total+len(content) > workspaceByteLimit {
			limited = true
			continue
		}
		total += len(content)
		tools.files[entry.Path] = content
	}
	return tools, limited, nil
}
