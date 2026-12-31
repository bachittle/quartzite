package api

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/bachittle/quartzite/internal/metrics"
	"github.com/bachittle/quartzite/internal/store"
)

func put(t testing.TB, path, body string, age time.Duration) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	when := time.Now().Add(-age)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}

func open(t testing.TB, vault string) *Service {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc, err := NewService(st, vault, metrics.New())
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func excerpt(svc *Service, title string) string {
	if d, ok := svc.Graph().Resolve(title); ok {
		return d.Excerpt
	}
	return "(gone)"
}

// A rescan skips files that look unchanged. These are the changes it must
// still notice.
func TestRescanNoticesChanges(t *testing.T) {
	vault, elsewhere := t.TempDir(), t.TempDir()
	in := func(n string) string { return filepath.Join(vault, n) }
	put(t, in("edited.md"), "before", time.Hour)
	put(t, in("quick.md"), "aaaa", 0)
	put(t, in("removed.md"), "here", time.Hour)
	put(t, filepath.Join(elsewhere, "target.md"), "aaaa", time.Hour)
	if err := os.Symlink(filepath.Join(elsewhere, "target.md"), in("linked.md")); err != nil {
		t.Skip("no symlinks here")
	}
	svc := open(t, vault)
	if err := svc.Reindex(); err != nil {
		t.Fatal(err)
	}

	put(t, in("edited.md"), "after", time.Minute)
	fi, err := os.Stat(in("quick.md"))
	if err != nil {
		t.Fatal(err)
	}
	put(t, in("quick.md"), "bbbb", 0) // same size, and the clock did not move
	if err := os.Chtimes(in("quick.md"), fi.ModTime(), fi.ModTime()); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(elsewhere, "target.md"), "bbbb", time.Hour)
	os.Remove(in("removed.md"))
	put(t, in("added.md"), "new", time.Hour)
	if err := svc.Reindex(); err != nil {
		t.Fatal(err)
	}

	for title, want := range map[string]string{
		"edited": "after", "quick": "bbbb", "linked": "bbbb", "removed": "(gone)", "added": "new",
	} {
		if got := excerpt(svc, title); got != want {
			t.Errorf("%s is %q, want %q", title, got, want)
		}
	}
}

// A file that cannot be read for a moment, such as one another program has
// locked, is read again next time although its size and time stay the same.
func TestRescanTriesAnUnreadableFileAgain(t *testing.T) {
	vault := t.TempDir()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	notes := []string{filepath.Join(vault, "mine.md"), filepath.Join(st.Root, "made.md")}
	for _, n := range notes {
		put(t, n, "text", time.Hour)
		os.Chmod(n, 0)
	}
	if _, err := os.ReadFile(notes[0]); err == nil {
		t.Skip("everything can be read here")
	}
	svc, err := NewService(st, vault, metrics.New())
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range notes {
		os.Chmod(n, 0o644)
	}
	if err := svc.Reindex(); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"mine", "made"} {
		if got := excerpt(svc, title); got != "text" {
			t.Errorf("%s is %q after it could be read again", title, got)
		}
	}
}

// Whatever a rescan is doing meanwhile, a document can be found as soon as the
// call that wrote it returns, linked to the vault note it names. Run it with
// -race: that is what notices two rebuilds at once.
func TestWritesShowAtOnce(t *testing.T) {
	vault := t.TempDir()
	for i := range 300 {
		put(t, filepath.Join(vault, fmt.Sprintf("note %d.md", i)), "text", time.Hour)
	}
	svc := open(t, vault)
	target, _ := svc.Graph().Resolve("note 7")

	stop := make(chan struct{})
	var busy sync.WaitGroup
	for _, rebuild := range []func(){func() { svc.Reindex() }, svc.Refresh, svc.Refresh} {
		busy.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					rebuild()
				}
			}
		})
	}
	defer func() { close(stop); busy.Wait() }()
	for i := range 40 {
		d, err := svc.Store.Create(store.CreateSpec{Title: fmt.Sprintf("made %d", i), Format: "md", Content: "see [[note 7]]"})
		if err != nil {
			t.Fatal(err)
		}
		svc.Refresh()
		if _, ok := svc.Doc(d.ID); !ok {
			t.Fatalf("document %d is missing right after it was written", i)
		}
		if n := len(svc.Graph().Backlinks(target.ID)); n != i+1 {
			t.Fatalf("after %d documents the note has %d backlinks", i+1, n)
		}
	}
}

func BenchmarkCreate(b *testing.B) {
	vault := b.TempDir()
	for i := range 10000 {
		put(b, filepath.Join(vault, fmt.Sprintf("note %d.md", i)), fmt.Sprintf("text [[note %d]] [[note %d]]", i/2, i/3), time.Hour)
	}
	svc := open(b, vault)
	for i := 0; b.Loop(); i++ {
		if _, err := svc.Store.Create(store.CreateSpec{Title: fmt.Sprintf("made %d", i), Format: "md", Content: "text"}); err != nil {
			b.Fatal(err)
		}
		svc.Refresh()
	}
}
