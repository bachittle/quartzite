// Package quartzite holds the files the program needs at run time, so that one
// downloaded binary is a complete install.
package quartzite

import (
	"embed"
	"io/fs"
)

//go:embed web seed-store
var files embed.FS

// Web is the dashboard and reader shell.
func Web() fs.FS { return sub("web") }

// SeedStore is what a brand-new store starts with.
func SeedStore() fs.FS { return sub("seed-store") }

func sub(dir string) fs.FS {
	f, err := fs.Sub(files, dir)
	if err != nil {
		panic(err) // only an invalid name can fail, and both are constants
	}
	return f
}
