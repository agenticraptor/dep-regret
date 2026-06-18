// Package cli implements the dep-regret command-line interface using only the
// standard library — no third-party command framework. An anti-bloat tool ought
// to keep its own dependency list at zero, so it does.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/agenticraptor/dep-regret/internal/buildinfo"
)

// Execute runs the CLI with the given arguments (typically os.Args[1:]) and
// returns a process exit code.
func Execute(args []string) int {
	if len(args) == 0 {
		return runScan(nil)
	}
	switch args[0] {
	case "scan":
		return runScan(args[1:])
	case "check":
		return runCheck(args[1:])
	case "inline":
		return runInline(args[1:])
	case "guard":
		return runGuard(args[1:])
	case "guard-check": // invoked by the installed shell hooks
		return runGuardCheck(args[1:])
	case "doctor":
		return runDoctor(args[1:])
	case "version", "--version", "-v":
		fmt.Println(buildinfo.String())
		return 0
	case "help", "--help", "-h":
		printHelp(os.Stdout)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "dep-regret: unknown command %q\n\n", args[0])
		printHelp(os.Stderr)
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprint(w, `dep-regret — do you actually need that dependency?

Stops your AI agent (or you) from importing a 40MB library for a 3-line job.
For any dependency it shows the install size, the transitive count, whether a
standard-library or native feature already does the job, and offers a one-key
agent prompt to inline it instead.

USAGE
  dep-regret [command] [flags]

COMMANDS
  scan [path]            Scan a project's manifests and rank dependencies by
                         "regret" (this is the default when no command is given)
  check <pkg>[@version]  Analyze a single package before you add it
  inline <pkg>           Print an agent-ready prompt to replace a dep with
                         native/vendored code (add --apply to draft it with an LLM)
  guard                  Print/install shell hooks that check packages at
                         'npm install' / 'pip install' / 'cargo add' / 'go get' time
  doctor                 Check your environment and the registry connection
  version                Print version information
  help                   Show this help

COMMON FLAGS
  -e, --ecosystem  npm | pypi | cargo | go   (check/inline; auto-detected otherwise)
  -f, --format     term | markdown | json | plain   (default: term)
      --offline    use only the embedded knowledge base (no network)
      --color      auto | always | never
  -o, --output     write to a file instead of stdout

EXAMPLES
  dep-regret                         # scan the current project
  dep-regret check moment            # should I add moment?
  dep-regret check left-pad@1.3.0    # a specific version
  dep-regret scan ./my-app -f markdown -o report.md
  dep-regret inline lodash | pbcopy  # copy an agent prompt to the clipboard

Learn more: https://github.com/agenticraptor/dep-regret
`)
}
