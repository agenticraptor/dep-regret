package cli

import (
	"flag"
	"fmt"
	"os"

	"github.com/agenticraptor/dep-regret/internal/analyze"
	"github.com/agenticraptor/dep-regret/internal/ecosystem"
	"github.com/agenticraptor/dep-regret/internal/registry"
)

func runCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	cf := addCommonFlags(fs)
	var eco string
	fs.StringVar(&eco, "ecosystem", "", "ecosystem: npm | pypi | cargo | go (auto-detected if omitted)")
	fs.StringVar(&eco, "e", "", "ecosystem (shorthand)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: dep-regret check <package>[@version] [flags]\n\nAnalyze a single package before you add it.\n\nFlags:")
		fs.PrintDefaults()
	}
	pos, err := parseArgs(fs, args)
	if err != nil {
		return 2
	}
	if len(pos) == 0 {
		fs.Usage()
		return 2
	}

	name, version := splitNameVersion(pos[0])
	e, inferred, err := resolveEcosystem(eco, ".")
	if err != nil {
		return fail("%v", err)
	}

	dep := ecosystem.Dependency{Name: name, Version: version, Ecosystem: e}
	client := registry.New(cf.offline)
	info := fetchAll(client, []ecosystem.Dependency{dep})[0]
	finding := analyze.Analyze(dep, info)

	w, opts, closeOut, err := cf.renderOptions()
	if err != nil {
		return fail("%v", err)
	}
	defer closeOut()

	if inferred && eco == "" && opts.Format == "term" {
		fmt.Fprintf(os.Stderr, "(assuming %s — use -e to choose a different ecosystem)\n", e.Display())
	}
	if err := renderFindingOut(w, finding, opts); err != nil {
		return fail("%v", err)
	}
	return 0
}
