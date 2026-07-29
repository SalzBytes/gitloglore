// Command gitloglore generates an elegant CHANGELOG.md from a git
// repository's Conventional Commits history.
package main

import (
	"os"

	"github.com/SalzBytes/gitloglore/internal/cli"

)

func main() {
	os.Exit(cli.Run(os.Stdout, os.Stderr, os.Args[1:]))
}
