// Command quartzite serves the Quartzite knowledge base.
//
// One binary, no dependencies: the web page and the starter documents are built
// in. Run from a clone of the repo, it uses the clone's own web/, seed-store/
// and store/ instead, so changes to the page show on reload.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/bachittle/quartzite"
	"github.com/bachittle/quartzite/internal/api"
	"github.com/bachittle/quartzite/internal/metrics"
	"github.com/bachittle/quartzite/internal/store"
)

// version is set when a release is built (see scripts/build-release.sh).
var version = ""

func main() {
	root := cloneRoot()

	addr := flag.String("addr", envOr("QUARTZITE_ADDR", "127.0.0.1:5003"),
		"listen address; :5003 also lets other devices on your network in, and there is no password")
	storeDir := flag.String("store", envOr("QUARTZITE_STORE", defaultStore(root)),
		"read-write document store; created and seeded if it does not exist yet")
	vaultDir := flag.String("vault", envOr("QUARTZITE_VAULT", ""),
		"read-only folder of existing notes (indexed, never written); empty runs store-only")
	webDir := flag.String("web", "", "folder to serve the web page from, instead of the one built in")
	watch := flag.Duration("watch", 3*time.Second, "rescan interval; 0 disables")
	allowHost := flag.String("allow-host", envOr("QUARTZITE_ALLOW_HOST", ""),
		"comma-separated domain names Quartzite answers to, such as notes.example.com; addresses and local names always work")
	trust := flag.String("trust", envOr("QUARTZITE_TRUST", ""),
		"comma-separated store paths of documents that may use the API and microphone when opened raw")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("quartzite %s (%s/%s)\n", versionString(), runtime.GOOS, runtime.GOARCH)
		return
	}
	if *storeDir == "" {
		log.Fatal("quartzite: no home folder to keep the store in; name one with -store")
	}

	web, seed := quartzite.Web(), quartzite.SeedStore()
	if root != "" {
		web, seed = os.DirFS(filepath.Join(root, "web")), os.DirFS(filepath.Join(root, "seed-store"))
	}
	if *webDir != "" {
		web = os.DirFS(*webDir)
	}

	if err := seedIfNew(*storeDir, seed); err != nil {
		log.Fatalf("quartzite: cannot seed store at %s: %v", *storeDir, err)
	}

	st, err := store.Open(*storeDir)
	if err != nil {
		log.Fatalf("quartzite: cannot open store at %s: %v", *storeDir, err)
	}

	mc := metrics.New()
	svc, err := api.NewService(st, *vaultDir, mc)
	if err != nil {
		log.Fatalf("quartzite: initial index failed: %v", err)
	}

	svc.Version = versionString()
	svc.Access = api.Access{Hosts: list(*allowHost), Trusted: list(*trust)}

	stats := svc.Stats()
	log.Printf("quartzite: indexed %d documents in %.1fms (%d store, %d vault, %d links, %d broken)",
		stats.Docs, stats.IndexTimeMS, stats.StoreDocs, stats.VaultDocs, stats.Links, stats.Broken)
	if *vaultDir == "" {
		log.Print("quartzite: no vault configured, running with store only")
	} else if _, err := os.Stat(*vaultDir); err != nil {
		log.Printf("quartzite: vault %s not readable, running with store only", *vaultDir)
	}

	stop := make(chan struct{})
	if *watch > 0 {
		go svc.Watch(*watch, stop)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           svc.Routes(web),
		ReadHeaderTimeout: 10 * time.Second,
		// No write timeout: SSE connections are intentionally long-lived.
		IdleTimeout: 120 * time.Second,
	}

	go func() {
		host, port, _ := net.SplitHostPort(*addr)
		log.Printf("quartzite: listening on http://localhost:%s  (store=%s vault=%s)", port, *storeDir, *vaultDir)
		if ip := net.ParseIP(host); host != "localhost" && !ip.IsLoopback() {
			log.Print("quartzite: other devices on this network can open it too, without a password")
		}
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("quartzite: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	close(stop)

	fmt.Println()
	log.Print("quartzite: shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("quartzite: forced shutdown: %v", err)
	}
}

// list splits a comma-separated flag, ignoring blanks.
func list(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// envOr reads an environment variable, falling back to def when unset or
// empty. Flags still win: an explicit -flag overrides whatever env supplied.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// seedIfNew copies the starter documents into a store that does not exist yet
// (or exists but holds no documents), so opening a brand-new store still gives
// you a working app. Viewers are documents, so an unseeded empty store would
// render nothing but markdown.
func seedIfNew(dst string, seed fs.FS) error {
	if entries, err := os.ReadDir(dst); err == nil {
		for _, e := range entries {
			if e.Name() != ".quartzite" && e.Name() != ".DS_Store" {
				return nil // store already has content; never overwrite
			}
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.CopyFS(dst, seed); err != nil {
		return err
	}
	log.Printf("quartzite: new store at %s, with a Welcome document to start from", dst)
	return nil
}

// cloneRoot finds the clone of this repo that the binary was built in, or
// returns "" for a binary that was downloaded or moved out of one.
func cloneRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	for range 4 {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.HasPrefix(string(mod), "module github.com/bachittle/quartzite\n") {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	return ""
}

// defaultStore is store/ in a clone, and otherwise a folder in the home folder
// that is easy to find and does not depend on where the program was started.
func defaultStore(root string) string {
	if root != "" {
		return filepath.Join(root, "store")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "quartzite-store")
}

// versionString is the release this binary came from. "go install" records the
// version by itself; a build from a clone is "dev".
func versionString() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && cloneRoot() == "" && strings.HasPrefix(bi.Main.Version, "v") {
		return bi.Main.Version
	}
	return "dev"
}
