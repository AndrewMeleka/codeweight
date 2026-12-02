// Command codeweight finds what makes a codebase heavy for AI coding tools.
package main

import (
	"os"

	"github.com/AndrewMeleka/codeweight/internal/cli"
)

func main() { os.Exit(cli.Execute()) }
