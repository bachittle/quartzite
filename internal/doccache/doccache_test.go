package doccache

import (
	"io/fs"
	"testing"
	"time"

	"github.com/bachittle/quartzite/internal/model"
)

type file struct {
	size int64
	mode fs.FileMode
	mod  time.Time
}

func (f file) Name() string       { return "a.md" }
func (f file) Size() int64        { return f.size }
func (f file) Mode() fs.FileMode  { return f.mode }
func (f file) ModTime() time.Time { return f.mod }
func (f file) IsDir() bool        { return false }
func (f file) Sys() any           { return nil }

func TestGet(t *testing.T) {
	read := time.Now()
	old := read.Add(-time.Hour)
	for name, c := range map[string]struct {
		then, now file
		want      bool
	}{
		"unchanged":            {file{4, 0o644, old}, file{4, 0o644, old}, true},
		"longer":               {file{4, 0o644, old}, file{5, 0o644, old}, false},
		"saved again":          {file{4, 0o644, old}, file{4, 0o644, old.Add(time.Minute)}, false},
		"read while still new": {file{4, 0o644, read}, file{4, 0o644, read}, false},
		"a symlink":            {file{4, fs.ModeSymlink, old}, file{4, fs.ModeSymlink, old}, false},
	} {
		cache := Cache{}
		cache.Put("a.md", c.then, read, &model.Doc{Title: "A"})
		d, ok := cache.Get("a.md", c.now)
		if ok != c.want {
			t.Errorf("%s: answered from the cache = %v, want %v", name, ok, c.want)
		}
		if ok {
			d.Title = "changed"
			if again, _ := cache.Get("a.md", c.now); again.Title != "A" {
				t.Errorf("%s: changing the document changed the cache", name)
			}
		}
	}
}
