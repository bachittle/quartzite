// Package doccache remembers what was parsed from each file, so a rescan reads
// only the files that changed.
package doccache

import (
	"io/fs"
	"time"

	"github.com/bachittle/quartzite/internal/model"
)

// settle is how long a file must have been left alone before its size and time
// are trusted. Some filesystems keep times to the second or two, so an edit
// right after a read could otherwise leave both looking the same.
const settle = 2 * time.Second

// Cache maps a path, relative to its corpus, to what was last read there. A
// scan fills a new one and drops the old, so deleted files do not pile up.
type Cache map[string]entry

type entry struct {
	size     int64
	modified time.Time
	read     time.Time
	doc      model.Doc
}

// Get returns a copy of the document parsed from this file, if the file has
// not changed since. A symlink is never answered from here: its own time says
// nothing about the note it leads to.
func (c Cache) Get(rel string, fi fs.FileInfo) (*model.Doc, bool) {
	e, ok := c[rel]
	if !ok || !fi.Mode().IsRegular() || e.size != fi.Size() || !e.modified.Equal(fi.ModTime()) {
		return nil, false
	}
	if e.read.Sub(e.modified) < settle {
		return nil, false
	}
	d := e.doc
	return &d, true
}

// Put records a document. read is the time just before its file was opened.
func (c Cache) Put(rel string, fi fs.FileInfo, read time.Time, d *model.Doc) {
	c[rel] = entry{size: fi.Size(), modified: fi.ModTime(), read: read, doc: *d}
}

// Keep carries an entry over from the scan before.
func (c Cache) Keep(rel string, from Cache) { c[rel] = from[rel] }
