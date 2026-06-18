package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/agenticraptor/dep-regret/internal/analyze"
	"github.com/agenticraptor/dep-regret/internal/ecosystem"
	"github.com/agenticraptor/dep-regret/internal/registry"
	"github.com/agenticraptor/dep-regret/internal/render"
)

// commonFlags are the output-related flags shared by most commands.
type commonFlags struct {
	format  string
	color   string
	offline bool
	output  string
}

func addCommonFlags(fs *flag.FlagSet) *commonFlags {
	c := &commonFlags{}
	// Register short and long names against the same variable.
	fs.StringVar(&c.format, "format", "term", "output format: term | markdown | json | plain")
	fs.StringVar(&c.format, "f", "term", "output format (shorthand)")
	fs.StringVar(&c.color, "color", "auto", "color output: auto | always | never")
	fs.BoolVar(&c.offline, "offline", false, "skip registry lookups; use the embedded knowledge base only")
	fs.StringVar(&c.output, "output", "", "write output to a file instead of stdout")
	fs.StringVar(&c.output, "o", "", "write output to a file (shorthand)")
	return c
}

// resolveColor decides whether to emit ANSI color for the given output file.
func (c *commonFlags) resolveColor(f *os.File) bool {
	switch strings.ToLower(c.color) {
	case "always":
		return true
	case "never":
		return false
	default: // auto
		if os.Getenv("NO_COLOR") != "" {
			return false
		}
		return render.IsTerminal(f)
	}
}

// normalizeFormat validates and canonicalizes the format flag.
func (c *commonFlags) normalizeFormat() (string, error) {
	switch strings.ToLower(c.format) {
	case "", "term", "terminal":
		return render.FormatTerm, nil
	case "md", "markdown":
		return render.FormatMarkdown, nil
	case "json":
		return render.FormatJSON, nil
	case "plain", "text":
		return render.FormatPlain, nil
	}
	return "", fmt.Errorf("unknown format %q (want term, markdown, json, or plain)", c.format)
}

// renderOptions builds the writer + render options, returning a closer for any
// opened output file.
func (c *commonFlags) renderOptions() (io.Writer, render.Options, func(), error) {
	format, err := c.normalizeFormat()
	if err != nil {
		return nil, render.Options{}, func() {}, err
	}
	if c.output != "" {
		f, err := os.Create(c.output)
		if err != nil {
			return nil, render.Options{}, func() {}, err
		}
		return f, render.Options{Format: format, Color: false}, func() { _ = f.Close() }, nil
	}
	return os.Stdout, render.Options{Format: format, Color: c.resolveColor(os.Stdout)}, func() {}, nil
}

// fetchAll looks up registry info for every dependency concurrently, preserving
// input order. With an offline client this returns instantly.
func fetchAll(client *registry.Client, deps []ecosystem.Dependency) []registry.Info {
	infos := make([]registry.Info, len(deps))
	if client == nil || client.Offline {
		for i, d := range deps {
			infos[i] = registry.Info{Name: d.Name, Ecosystem: d.Ecosystem, DirectDeps: -1, Source: "offline"}
		}
		return infos
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	const workers = 8
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, d := range deps {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, d ecosystem.Dependency) {
			defer wg.Done()
			defer func() { <-sem }()
			infos[i] = client.Fetch(ctx, d)
		}(i, d)
	}
	wg.Wait()
	return infos
}

// splitNameVersion splits "name@version" while respecting npm scoped names
// like "@scope/pkg@1.2.3".
func splitNameVersion(s string) (name, version string) {
	if s == "" {
		return "", ""
	}
	at := strings.LastIndex(s, "@")
	if at <= 0 { // no '@', or only the leading scope '@'
		return s, ""
	}
	return s[:at], s[at+1:]
}

// resolveEcosystem picks an ecosystem from an explicit flag, otherwise infers it
// from the current directory. The bool reports whether the choice was inferred.
func resolveEcosystem(explicit, dir string) (ecosystem.Ecosystem, bool, error) {
	if explicit != "" {
		e := ecosystem.Ecosystem(strings.ToLower(explicit))
		switch explicit {
		case "npm", "node", "js":
			e = ecosystem.NPM
		case "pypi", "pip", "python", "py":
			e = ecosystem.PyPI
		case "cargo", "rust", "crates":
			e = ecosystem.Cargo
		case "go", "golang", "gomod":
			e = ecosystem.Go
		}
		if !e.Valid() {
			return "", false, fmt.Errorf("unknown ecosystem %q (want npm, pypi, cargo, or go)", explicit)
		}
		return e, false, nil
	}
	detected := ecosystem.Detect(dir)
	if len(detected) == 1 {
		return detected[0], true, nil
	}
	return ecosystem.NPM, true, nil
}

// parseArgs parses flags that may appear before, after, or interspersed with
// positional arguments — unlike flag.FlagSet.Parse, which stops at the first
// positional. It returns the collected positional arguments.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var positionals []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return positionals, nil
		}
		positionals = append(positionals, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func renderReportOut(w io.Writer, r analyze.Report, o render.Options) error {
	return render.Report(w, r, o)
}

func renderFindingOut(w io.Writer, f analyze.Finding, o render.Options) error {
	return render.Finding(w, f, o)
}

func fail(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "dep-regret: "+format+"\n", args...)
	return 1
}
