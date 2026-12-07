package core

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func (s *Store) Folder(name, path string, create bool) (Project, error) {
	if !filepath.IsAbs(path) || len(path) > 4096 || strings.ContainsFunc(path, unicode.IsControl) || !boundedText(strings.TrimSpace(name), 90) {
		return Project{}, errors.New("enter a project name and absolute folder path")
	}
	path = filepath.Clean(path)
	if create {
		parent, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err != nil {
			return Project{}, errors.New("parent folder must exist")
		}
		path = filepath.Join(parent, filepath.Base(path))
		if err = os.Mkdir(path, 0700); err != nil {
			return Project{}, errors.New("could not create new folder; use existing folder mode if it already exists")
		}
	}
	root, err := filepath.EvalSymlinks(path)
	if err != nil {
		return Project{}, errors.New("folder not found")
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return Project{}, errors.New("choose an existing directory")
	}
	return s.registerRoot(name, root)
}
