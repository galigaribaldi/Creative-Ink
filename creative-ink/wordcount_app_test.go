package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGetWordCountWithoutFolder(t *testing.T) {
	got, err := NewApp().GetWordCount()
	if err != nil || got.Root != "" || got.Words != 0 || got.Files != 0 {
		t.Fatalf("count: %+v, %v", got, err)
	}
}
func TestFreshDiagnostics(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "main.tex")
	log := filepath.Join(dir, "main.log")
	if err := os.WriteFile(log, []byte("! Error.\nl.12 text\n"), 0600); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	old := start.Add(-time.Minute)
	if err := os.Chtimes(log, old, old); err != nil {
		t.Fatal(err)
	}
	if got := freshDiagnostics(target, dir, start); len(got) != 0 || got == nil {
		t.Fatalf("old log: %+v", got)
	}
	fresh := start.Add(time.Minute)
	if err := os.Chtimes(log, fresh, fresh); err != nil {
		t.Fatal(err)
	}
	if got := freshDiagnostics(target, dir, start); len(got) != 1 || got[0].Line != 12 {
		t.Fatalf("fresh log: %+v", got)
	}
}
