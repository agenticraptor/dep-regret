package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/agenticraptor/dep-regret/internal/analyze"
	"github.com/agenticraptor/dep-regret/internal/ecosystem"
	"github.com/agenticraptor/dep-regret/internal/registry"
	"github.com/agenticraptor/dep-regret/internal/render"
)

func runScan(args []string) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	cf := addCommonFlags(fs)
	var flaggedOnly bool
	var top int
	fs.BoolVar(&flaggedOnly, "flagged", false, "show only flagged dependencies (REVIEW/RECONSIDER/REGRET)")
	fs.IntVar(&top, "top", 0, "show only the top N most-regretted dependencies (0 = all)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: dep-regret scan [path] [flags]\n\nScan a project's manifests and rank its dependencies by regret.\n\nFlags:")
		fs.PrintDefaults()
	}
	pos, err := parseArgs(fs, args)
	if err != nil {
		return 2
	}

	dir := "."
	if len(pos) > 0 {
		dir = pos[0]
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return fail("%q is not a directory", dir)
	}

	ecos := ecosystem.Detect(dir)
	if len(ecos) == 0 {
		return fail("no supported manifests found in %q (looked for package.json, requirements.txt, pyproject.toml, Cargo.toml, go.mod)", dir)
	}
	parsed, err := ecosystem.ParseDir(dir)
	if err != nil {
		return fail("reading manifests: %v", err)
	}
	// Indirect/transitive dependencies (e.g. Go's `// indirect`) aren't direct
	// choices you can act on, so they're excluded from the scan.
	deps := make([]ecosystem.Dependency, 0, len(parsed))
	for _, d := range parsed {
		if d.Indirect {
			continue
		}
		deps = append(deps, d)
	}

	// A quiet heads-up for interactive scans, since live lookups take a moment.
	if !cf.offline && len(deps) > 0 && cf.output == "" && render.IsTerminal(os.Stderr) {
		word := "dependencies"
		if len(deps) == 1 {
			word = "dependency"
		}
		fmt.Fprintf(os.Stderr, "Looking up %d %s from registries… (use --offline to skip)\n", len(deps), word)
	}

	client := registry.New(cf.offline)
	infos := fetchAll(client, deps)

	findings := make([]analyze.Finding, 0, len(deps))
	for i, d := range deps {
		f := analyze.Analyze(d, infos[i])
		if flaggedOnly && (f.Verdict == analyze.VerdictKeep) {
			continue
		}
		findings = append(findings, f)
	}

	abs, _ := filepath.Abs(dir)
	report := analyze.NewReport(abs, ecos, findings)
	if top > 0 && top < len(report.Findings) {
		report.Findings = report.Findings[:top]
	}

	w, opts, closeOut, err := cf.renderOptions()
	if err != nil {
		return fail("%v", err)
	}
	defer closeOut()
	if err := renderReportOut(w, report, opts); err != nil {
		return fail("%v", err)
	}
	return 0
}
