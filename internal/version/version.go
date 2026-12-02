// Package version holds build metadata injected via -ldflags.
package version

import (
	"fmt"
	"os"
)

// Version is the codeweight version. Overridden at build time:
//
//	go build -ldflags "-X github.com/AndrewMeleka/codeweight/internal/version.Version=v0.1.0"
var Version = "dev"

// CacheKey identifies this build for cache invalidation. Release builds use
// Version. Development builds ("dev") also include the executable's size and
// modification time, so rule changes made during development invalidate caches.
func CacheKey() string {
	if Version != "dev" {
		return Version
	}
	exe, err := os.Executable()
	if err != nil {
		return Version
	}
	st, err := os.Stat(exe)
	if err != nil {
		return Version
	}
	return fmt.Sprintf("dev-%d-%d", st.Size(), st.ModTime().UnixNano())
}
