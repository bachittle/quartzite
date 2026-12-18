package store

import (
	"os"
	"path/filepath"
	"testing"
)

// A store's working space — dot- and underscore-prefixed entries — sits on
// disk beside the shards without being indexed as shards itself.
func TestScanSkipsWorkingSpace(t *testing.T) {
	root := t.TempDir()
	files := []string{
		"artifacts/lane/board/index.html",
		"artifacts/lane/notes.md",
		"artifacts/lane/_loop/check.py",
		"artifacts/lane/_loop/scratch/verify.cjs",
		"_drafts/idea.md",
		".hidden/secret.md",
	}
	for _, f := range files {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Scan(); err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, d := range s.Docs() {
		got = append(got, d.Path)
	}
	want := []string{"artifacts/lane/board", "artifacts/lane/notes.md"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("indexed %v, want %v", got, want)
	}
}
