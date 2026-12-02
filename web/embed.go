// Package web embeds the built dashboard (web/dist). Rebuild it with
// `pnpm --dir web build`; the output is committed so `go install` needs no Node.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dist returns the built dashboard files rooted at dist/.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // impossible: dist is embedded at build time
	}
	return sub
}
