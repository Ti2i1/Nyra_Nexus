package core

import (
	"archive/zip"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestProposalValidationAndExport(t *testing.T) {
	raw := "```json\n" + `{"summary":"fixture","files":[{"path":"src/main.go","content":"package main\n"}]}` + "\n```"
	p, err := parseProposal(raw)
	if err != nil || len(p.Files) != 1 {
		t.Fatal(p, err)
	}
	dest := filepath.Join(t.TempDir(), "proposal.zip")
	if err = writeProposalZip(dest, p); err != nil {
		t.Fatal(err)
	}
	if err = writeProposalZip(dest, p); err == nil {
		t.Fatal("overwrote existing archive")
	}
	z, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 1 || z.File[0].Name != "src/main.go" {
		t.Fatal("wrong export")
	}
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	data, err := io.ReadAll(r)
	if err != nil || string(data) != "package main\n" {
		t.Fatal(string(data), err)
	}
}
func TestProposalRejectsUnsafePaths(t *testing.T) {
	for _, path := range []string{"../outside", "a/../../out", "/root", "C:/root", "a\\b", ".git/config", "CON.txt", "a/file:stream", "AUX", "test.", ".env", "a//b", "a/./b"} {
		if safeProposalPath(path) {
			t.Errorf("accepted %s", path)
		}
	}
	for _, p := range []string{`{"summary":"x","files":[{"path":"a","content":"x"},{"path":"A","content":"y"}]}`, `{"summary":"x","files":[{"path":"a","content":"x"},{"path":"a/b","content":"y"}]}`, `{"summary":"x","files":[],"other":true}`, `{"summary":"x","files":[{"path":"test","content":"` + strings.Repeat("a", 22000) + `"}]}`} {
		if _, err := parseProposal(p); err == nil {
			t.Error("invalid proposal accepted")
		}
	}
}
func TestGPUCounterParsing(t *testing.T) {
	v, err := parseGPUCounters("0, NVIDIA RTX 2060 SUPER, 42, 4096, 8192\n1, Unsupported, N/A, N/A, N/A\n")
	if err != nil || len(v) != 1 || v[0].UsedMiB != 4096 || v[0].Util != 42 {
		t.Fatalf("%+v %v", v, err)
	}
	if _, err = parseGPUCounters("0, Card, 101, 9, 8\n"); err == nil {
		t.Fatal("invalid GPU values accepted")
	}
}
