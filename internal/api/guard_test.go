package api

import (
	"bytes"
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bachittle/quartzite/internal/metrics"
	"github.com/bachittle/quartzite/internal/store"
)

// Who gets in. Each case is a request as a browser or a program really sends it.
func TestGuard(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"plain", "trusted"} {
		if err := os.WriteFile(filepath.Join(root, n+".html"), []byte("<!doctype html><title>"+n+"</title>"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := NewService(st, "", metrics.New())
	if err != nil {
		t.Fatal(err)
	}
	svc.Access = Access{Hosts: []string{"notes.example.com", ".home.example.org"}, Trusted: []string{"trusted.html"}}
	app := svc.Routes(os.DirFS(t.TempDir()))
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	send := func(method, host, path, body string, headers ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		for i := 0; i < len(headers); i += 2 {
			r.Header.Set(headers[i], headers[i+1])
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}

	for host, want := range map[string]int{
		"localhost:5003": 200, "127.0.0.1:5003": 200, "[::1]:5003": 200, "192.168.0.10:5003": 200,
		"mac-mini:5003": 200, "mac-mini.local:5003": 200, "notes.example.com": 200, "NOTES.example.com.": 200, "a.home.example.org": 200,
		"evil.example:5003": 403, "localhost.evil.example": 403, "127.0.0.1.evil.example": 403, "evilnotes.example.com": 403, "home.example.org.evil.example": 403,
	} {
		logged.Reset()
		if got := send("GET", host, "/api/health", "").Code; got != want {
			t.Errorf("Host %s: got %d, want %d", host, got, want)
		}
		if said := logged.String(); (want == 403) != strings.Contains(said, host) {
			t.Errorf("Host %s: logged %q", host, said)
		}
	}

	const doc = `{"title":"x","format":"md","content":"x"}`
	for _, c := range []struct {
		who     string
		want    int
		headers []string
	}{
		{"curl or an agent", 201, nil},
		{"the shell", 201, []string{"Sec-Fetch-Site", "same-origin", "Origin", "http://localhost:5003"}},
		{"the shell in an older browser", 201, []string{"Origin", "http://localhost:5003"}},
		{"another website, as a plain form post", 403, []string{"Sec-Fetch-Site", "cross-site", "Origin", "https://evil.example", "Content-Type", "text/plain"}},
		{"another website in an older browser", 403, []string{"Origin", "https://evil.example", "Content-Type", "text/plain"}},
		{"another app on localhost", 403, []string{"Sec-Fetch-Site", "same-site", "Origin", "http://localhost:3000"}},
		{"a sandboxed document", 403, []string{"Sec-Fetch-Site", "cross-site", "Origin", "null"}},
	} {
		logged.Reset()
		w := send("POST", "localhost:5003", "/api/docs", strings.Replace(doc, `"x"`, `"`+c.who+`"`, 1), c.headers...)
		if w.Code != c.want {
			t.Errorf("creating a document from %s: got %d, want %d: %s", c.who, w.Code, c.want, w.Body)
		}
		if said := logged.String(); (c.want == 403) != strings.Contains(said, "refused POST /api/docs from") {
			t.Errorf("creating a document from %s: logged %q", c.who, said)
		}
		if w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s: the answer is readable by other origins", c.who)
		}
	}

	for _, d := range svc.Docs() {
		if d.Format != "html" {
			continue
		}
		boxed := func(path string) bool {
			return strings.HasPrefix(send("GET", "localhost:5003", path, "").Header().Get("Content-Security-Policy"), "sandbox ")
		}
		if got, want := boxed("/d/"+d.ID+"/"), d.Path != "trusted.html"; got != want {
			t.Errorf("%s opened raw: sandboxed is %v, want %v", d.Path, got, want)
		}
		if !boxed("/api/docs/" + d.ID + "/raw") {
			t.Errorf("%s: its raw bytes are served as a page with Quartzite's origin", d.Path)
		}
	}
}
