package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// Pins holds the documents the user wants within reach, in the order they
// chose.
//
// Like the archive, this is Quartzite's state about a document and not part of
// it, so pinning never dirties a file, works on read-only vault notes, and is
// the same in every browser.
type Pins struct {
	path string

	mu  sync.RWMutex
	ids []string
}

// OpenPins loads pins from a store's metadata directory.
func OpenPins(storeRoot string) (*Pins, error) {
	dir := filepath.Join(storeRoot, metaDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	p := &Pins{path: filepath.Join(dir, "pinned.json")}
	if b, err := os.ReadFile(p.path); err == nil {
		var list []string
		if json.Unmarshal(b, &list) == nil {
			p.ids = list
		}
	}
	return p, nil
}

// replace persists a new list and only then adopts it, so a failed write never
// leaves memory and disk disagreeing. Caller holds the lock.
func (p *Pins) replace(ids []string) error {
	b, err := json.MarshalIndent(ids, "", "  ")
	if err != nil {
		return err
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, p.path); err != nil {
		return err
	}
	p.ids = ids
	return nil
}

// Is reports whether a document is pinned.
func (p *Pins) Is(id string) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Contains(p.ids, id)
}

// Set pins a document at the end of the list, or unpins it.
func (p *Pins) Set(id string, pinned bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	at := slices.Index(p.ids, id)
	if pinned == (at >= 0) {
		return nil
	}
	next := slices.Clone(p.ids)
	if pinned {
		next = append(next, id)
	} else {
		next = slices.Delete(next, at, at+1)
	}
	return p.replace(next)
}

// Order rearranges the pins to follow ids.
//
// It only ever rearranges. An identifier that is not pinned is ignored, and a
// pin the caller left out keeps its place at the end: a browser cannot see a
// pin whose document is archived or briefly unreadable, and must not drop it by
// not mentioning it.
func (p *Pins) Order(ids []string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	next := make([]string, 0, len(p.ids))
	for _, id := range append(slices.Clone(ids), p.ids...) {
		if slices.Contains(p.ids, id) && !slices.Contains(next, id) {
			next = append(next, id)
		}
	}
	if slices.Equal(next, p.ids) {
		return nil
	}
	return p.replace(next)
}

// IDs returns the pins in order, including any whose document is missing.
func (p *Pins) IDs() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.ids)
}
