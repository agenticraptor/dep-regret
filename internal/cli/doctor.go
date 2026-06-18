package cli

import (
	"flag"
	"fmt"
	"os"

	"github.com/agenticraptor/dep-regret/internal/buildinfo"
	"github.com/agenticraptor/dep-regret/internal/ecosystem"
	"github.com/agenticraptor/dep-regret/internal/knowledge"
	"github.com/agenticraptor/dep-regret/internal/llm"
	"github.com/agenticraptor/dep-regret/internal/registry"
)

func runDoctor(args []string) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	var offline bool
	fs.BoolVar(&offline, "offline", false, "skip the registry connectivity check")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: dep-regret doctor [--offline]\n\nCheck your environment, the embedded knowledge base, and registry access.")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}

	fmt.Println(buildinfo.String())
	fmt.Println()

	// Knowledge base.
	fmt.Printf("✓ Knowledge base: %d curated entries", knowledge.Count())
	parts := make([]string, 0, len(ecosystem.All()))
	for _, e := range ecosystem.All() {
		parts = append(parts, fmt.Sprintf("%s %d", e.Display(), knowledge.CountFor(e)))
	}
	fmt.Printf(" (%s)\n", joinComma(parts))

	// Project detection.
	if ecos := ecosystem.Detect("."); len(ecos) > 0 {
		deps, _ := ecosystem.ParseDir(".")
		names := make([]string, 0, len(ecos))
		for _, e := range ecos {
			names = append(names, e.Display())
		}
		fmt.Printf("✓ Current directory: %s manifest(s) found, %d dependencies\n", joinComma(names), len(deps))
	} else {
		fmt.Println("• Current directory: no supported manifests here (cd into a project to scan it)")
	}

	// LLM provider.
	if p := llm.Detect(); p != nil {
		fmt.Printf("✓ LLM provider for `inline --apply`: %s (%s)\n", p.Name(), p.Model())
	} else {
		fmt.Println("• LLM provider: none configured (optional — set ANTHROPIC_API_KEY, OPENAI_API_KEY, or OLLAMA_HOST)")
	}

	// Registry connectivity.
	if offline {
		fmt.Println("• Registry check skipped (--offline)")
	} else {
		client := registry.New(false)
		info := fetchAll(client, []ecosystem.Dependency{{Name: "left-pad", Ecosystem: ecosystem.NPM}})[0]
		if info.OK {
			fmt.Printf("✓ Registry reachable (npm) — live size lookups available\n")
		} else {
			fmt.Println("• Registry not reachable — dep-regret will use offline estimates (this is fine)")
		}
	}
	return 0
}

func joinComma(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ", "
		}
		out += p
	}
	return out
}
