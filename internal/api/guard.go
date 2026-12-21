package api

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"slices"
	"strings"

	"github.com/bachittle/quartzite/internal/model"
)

// Access is who may talk to Quartzite, beyond the defaults in guard.
type Access struct {
	// Hosts are extra names Quartzite answers to, for a reverse proxy or a
	// domain of your own. A leading dot covers every name under it.
	Hosts []string
	// Trusted are store paths of documents served with Quartzite's own origin
	// when opened raw, so they can use the API and ask for the microphone. A
	// document cannot put itself on this list.
	Trusted []string
}

// shardSandbox is what a document may do. It matches the sandbox attribute on
// the reader's frame, so opening a document raw gives it nothing extra.
const shardSandbox = "sandbox allow-scripts allow-forms allow-popups allow-pointer-lock"

// guard refuses requests that some other website made through the user's
// browser.
//
// Quartzite has no login: reaching it is what grants access. But every page
// open in the browser can reach localhost too, so a request has to show it did
// not come from one of them. Programs such as curl or an agent send none of the
// headers checked here and are unaffected.
//
// Only refusals are logged. Open pages make requests all the time, but a refusal
// means a site tried something, or the user's own setup needs a flag.
func (s *Service) guard(next http.Handler) http.Handler {
	cross := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.Access.allowsHost(r.Host) {
			log.Printf("quartzite: refused %s %.200s: addressed to %.200q", r.Method, r.URL.EscapedPath(), r.Host)
			writeErr(w, 403, fmt.Sprintf("Quartzite does not answer to the name %q; if that is how you reach it, start it with -allow-host", hostname(r.Host)))
			return
		}
		if cross.Check(r) != nil {
			log.Printf("quartzite: refused %s %.200s from %.200q", r.Method, r.URL.EscapedPath(), r.Header.Get("Origin"))
			writeErr(w, 403, "refused: this request came from another website or from inside a document")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// allowsHost defends against DNS rebinding, where a hostile site points its own
// domain at 127.0.0.1 and becomes same-origin with Quartzite. That needs a name
// in public DNS, so addresses, localhost and local network names are safe.
func (a Access) allowsHost(hostport string) bool {
	h := hostname(hostport)
	if net.ParseIP(h) != nil || !strings.Contains(h, ".") ||
		strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") {
		return true
	}
	return slices.ContainsFunc(a.Hosts, func(want string) bool {
		want = strings.ToLower(want)
		return h == want || strings.HasPrefix(want, ".") && strings.HasSuffix(h, want)
	})
}

func hostname(hostport string) string {
	h := hostport
	if name, _, err := net.SplitHostPort(hostport); err == nil {
		h = name
	}
	return strings.ToLower(strings.TrimSuffix(strings.Trim(h, "[]"), "."))
}

// confine puts a document in the same sandbox the reader gives it. Without this
// a document opened at its own URL would share Quartzite's origin, and could
// rewrite the store.
func (s *Service) confine(w http.ResponseWriter, d *model.Doc) {
	if d.Source != model.SourceStore || !slices.Contains(s.Access.Trusted, d.Path) {
		w.Header().Set("Content-Security-Policy", shardSandbox)
	}
}

// shellOnly keeps other sites from framing the shell and steering clicks in it.
func shellOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'self'")
		next.ServeHTTP(w, r)
	})
}
