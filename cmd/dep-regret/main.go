// Command dep-regret tells you whether a dependency is worth it before your AI
// agent (or you) adds a 40MB library for a 3-line job.
//
// See https://github.com/agenticraptor/dep-regret.
package main

import (
	"os"

	"github.com/agenticraptor/dep-regret/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:]))
}
