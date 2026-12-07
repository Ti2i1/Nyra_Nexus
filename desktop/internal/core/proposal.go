package core

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type ProposedFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}
type Proposal struct {
	Summary string         `json:"summary"`
	Files   []ProposedFile `json:"files"`
}
type ExportParams struct {
	RunID       string `json:"runId"`
	Destination string `json:"destination"`
}

// Proposals are untrusted data. A ZIP can be exported only on explicit operator
// action; no file is written into a repository, opened or executed by the core.
const candidateByteLimit = 256 * 1024
const candidateJSONLimit = 512 * 1024

func parseProposal(raw string) (Proposal, error) {
	return parseProposalLimits(raw, 24*1024, 20*1024, 20, 4000)
}
func parseStagedProposal(raw string) (Proposal, error) {
	return parseProposalLimits(raw, candidateJSONLimit, candidateByteLimit, 64, 20000)
}
func parseProposalLimits(raw string, jsonLimit, byteLimit, fileLimit, summaryLimit int) (Proposal, error) {
	var p Proposal
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```json\n") && strings.HasSuffix(raw, "```") {
		raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(raw, "```json\n"), "```"))
	}
	if len(raw) > jsonLimit || !utf8.ValidString(raw) {
		return p, errors.New("proposal exceeds limit")
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&p); err != nil || decoder.Decode(new(any)) != io.EOF {
		return Proposal{}, errors.New("lead did not return a valid structured file proposal")
	}
	if len(p.Summary) > summaryLimit || len(p.Files) == 0 || len(p.Files) > fileLimit {
		return Proposal{}, errors.New("proposal exceeds file count or summary limit")
	}
	names := map[string]bool{}
	total := 0
	for _, f := range p.Files {
		if !safeProposalPath(f.Path) || !utf8.ValidString(f.Content) || strings.ContainsRune(f.Content, 0) {
			return Proposal{}, errors.New("proposal contains an unsafe path or non-text content")
		}
		total += len(f.Content)
		name := strings.ToLower(f.Path)
		if names[name] {
			return Proposal{}, errors.New("duplicate file path")
		}
		names[name] = true
	}
	if total > byteLimit {
		return Proposal{}, errors.New("proposed files exceed configured byte limit")
	}
	for name := range names {
		parts := strings.Split(name, "/")
		for i := 1; i < len(parts); i++ {
			if names[strings.Join(parts[:i], "/")] {
				return Proposal{}, errors.New("file/directory path conflict")
			}
		}
	}
	return p, nil
}
func safeProposalPath(path string) bool {
	if path == "" || len(path) > 180 || strings.HasPrefix(path, "/") || strings.ContainsAny(path, "\\:\x00") {
		return false
	}
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." || part == ".." || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") || strings.HasPrefix(part, " ") {
			return false
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == ' ') {
				return false
			}
		}
		lower := strings.ToLower(part)
		stem, _, _ := strings.Cut(lower, ".")
		if lower == ".git" || lower == ".env" || strings.HasPrefix(lower, ".env.") || lower == ".ssh" || lower == ".aws" || stem == "con" || stem == "prn" || stem == "aux" || stem == "nul" || stem == "conin$" || stem == "conout$" {
			return false
		}
		if len(stem) == 4 && (strings.HasPrefix(stem, "com") || strings.HasPrefix(stem, "lpt")) && stem[3] >= '0' && stem[3] <= '9' {
			return false
		}
	}
	return true
}
func writeProposalZip(path string, p Proposal) error {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".zip") || len(path) > 4096 {
		return errors.New("choose an absolute path for a new .zip file")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("cannot create export; choose a new filename (existing files are never overwritten)")
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(path)
		}
	}()
	archive := zip.NewWriter(f)
	for _, file := range p.Files {
		header := &zip.FileHeader{Name: file.Path, Method: zip.Deflate}
		header.SetMode(0600)
		w, e := archive.CreateHeader(header)
		if e != nil {
			return e
		}
		if _, e = io.WriteString(w, file.Content); e != nil {
			return e
		}
	}
	if err = archive.Close(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	ok = true
	return nil
}
func (s *Store) GetProposal(id string) (Proposal, error) {
	v, err := s.GetTeamRun(id)
	if err != nil {
		return Proposal{}, err
	}
	if v.Status != "completed" && !(v.TaskMode && v.Status != "running" && v.Report != "") {
		return Proposal{}, errors.New("only completed runs can supply a file proposal")
	}
	if v.StageEdits {
		return parseStagedProposal(v.Report)
	}
	return parseProposal(v.Report)
}
func (s *Store) ExportProposal(p ExportParams) error {
	v, err := s.GetProposal(p.RunID)
	if err != nil {
		return err
	}
	return writeProposalZip(p.Destination, v)
}
