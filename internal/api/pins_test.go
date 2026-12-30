package api

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bachittle/quartzite/internal/metrics"
	"github.com/bachittle/quartzite/internal/model"
	"github.com/bachittle/quartzite/internal/store"
)

// Pins, as a browser sees them: ordered, kept across a restart, and never
// touching the documents themselves.
func TestPins(t *testing.T) {
	root := t.TempDir()
	old := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	for _, n := range []string{"a", "b", "c", "d"} {
		p := filepath.Join(root, n+".md")
		if err := os.WriteFile(p, []byte("# "+n), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}

	var svc *Service
	start := func() {
		t.Helper()
		st, err := store.Open(root)
		if err != nil {
			t.Fatal(err)
		}
		if svc, err = NewService(st, "", metrics.New()); err != nil {
			t.Fatal(err)
		}
	}
	call := func(method, path, body string, want int) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		svc.Routes(os.DirFS(t.TempDir())).ServeHTTP(w, httptest.NewRequest(method, "http://localhost:5003"+path, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s %s = %d, want %d: %s", method, path, w.Code, want, w.Body)
		}
		return w.Body.Bytes()
	}
	pinned := func() string {
		t.Helper()
		var r struct{ Docs []struct{ Path string } }
		if err := json.Unmarshal(call("GET", "/api/pins", "", 200), &r); err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, d := range r.Docs {
			names = append(names, strings.TrimSuffix(d.Path, ".md"))
		}
		return strings.Join(names, " ")
	}
	expect := func(want, after string) {
		t.Helper()
		if got := pinned(); got != want {
			t.Fatalf("after %s: pins are %q, want %q", after, got, want)
		}
	}

	start()
	id := map[string]string{}
	for _, d := range svc.Docs() {
		id[strings.TrimSuffix(d.Path, ".md")] = d.ID
	}
	order := func(names ...string) string {
		ids := []string{}
		for _, n := range names {
			ids = append(ids, id[n])
		}
		b, _ := json.Marshal(map[string][]string{"ids": ids})
		return string(b)
	}

	expect("", "a fresh start")
	for _, n := range []string{"a", "b", "c", "b"} { // pinning twice is not an error
		call("PATCH", "/api/docs/"+id[n], `{"pinned":true}`, 200)
	}
	expect("a b c", "pinning a, b, c")

	call("PUT", "/api/pins", order("c", "a", "b"), 200)
	expect("c a b", "reordering")
	call("PUT", "/api/pins", order("b", "d"), 200)
	expect("b c a", "an order that names an unpinned document and leaves two out")

	start()
	expect("b c a", "a restart")

	call("PATCH", "/api/docs/"+id["c"], `{"archived":true}`, 200)
	expect("b a", "archiving c")
	call("PATCH", "/api/docs/"+id["c"], `{"archived":false}`, 200)
	expect("b c a", "restoring c")

	call("PATCH", "/api/docs/"+id["b"], `{"pinned":false}`, 200)
	expect("c a", "unpinning b")

	call("PATCH", "/api/docs/nope", `{"pinned":true}`, 404)
	call("PUT", "/api/pins", `{}`, 400)
	if !slices.ContainsFunc(svc.Docs(), func(d *model.Doc) bool { return d.ID == id["a"] && d.Pinned }) {
		t.Error("a pinned document does not say so in lists")
	}
	for _, d := range svc.Docs() {
		if !d.Modified.Equal(old) {
			t.Errorf("%s: pinning changed its modified time", d.Path)
		}
	}
}
