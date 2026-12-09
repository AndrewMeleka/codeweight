// Package version holds build metadata injected via -ldflags.
package version

// Version is the codeweight version. Overridden at build time:
//
//	go build -ldflags "-X github.com/AndrewMeleka/codeweight/internal/version.Version=v0.1.0"
var Version = "dev"
