package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/agenticraptor/dep-regret/internal/analyze"
	"github.com/agenticraptor/dep-regret/internal/ecosystem"
	"github.com/agenticraptor/dep-regret/internal/inline"
	"github.com/agenticraptor/dep-regret/internal/llm"
	"github.com/agenticraptor/dep-regret/internal/registry"
)

func runInline(args []string) int {
	fs := flag.NewFlagSet("inline", flag.ContinueOnError)
	var eco string
	var offline, apply bool
	fs.StringVar(&eco, "ecosystem", "", "ecosystem: npm | pypi | cargo | go (auto-detected if omitted)")
	fs.StringVar(&eco, "e", "", "ecosystem (shorthand)")
	fs.BoolVar(&offline, "offline", false, "skip the registry size lookup")
	fs.BoolVar(&apply, "apply", false, "draft the replacement with a configured LLM (Anthropic/OpenAI/Ollama)")
	fs.BoolVar(&apply, "ai", false, "alias for --apply")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: dep-regret inline <package> [flags]\n\nPrint an agent-ready prompt to replace a dependency with native/vendored code.\nWith --apply and a configured LLM, dep-regret drafts the replacement itself.\n\nFlags:")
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
	e, _, err := resolveEcosystem(eco, ".")
	if err != nil {
		return fail("%v", err)
	}

	dep := ecosystem.Dependency{Name: name, Version: version, Ecosystem: e, Manifest: defaultManifest(e)}
	client := registry.New(offline)
	info := fetchAll(client, []ecosystem.Dependency{dep})[0]
	finding := analyze.Analyze(dep, info)

	prompt := inline.Prompt(finding)

	if !apply {
		fmt.Println(prompt)
		return 0
	}

	provider := llm.Detect()
	if provider == nil {
		fmt.Fprintln(os.Stderr, "(no LLM provider configured — set ANTHROPIC_API_KEY, OPENAI_API_KEY, or OLLAMA_HOST. Printing the prompt instead.)")
		fmt.Println(prompt)
		return 0
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	fmt.Fprintf(os.Stderr, "(drafting replacement with %s/%s…)\n", provider.Name(), provider.Model())
	out, err := provider.Complete(ctx, inlineSystemPrompt, prompt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dep-regret: LLM request failed (%v). Printing the prompt instead.\n", err)
		fmt.Println(prompt)
		return 0
	}
	fmt.Println(out)
	return 0
}

const inlineSystemPrompt = "You are a senior engineer helping remove an unnecessary dependency. " +
	"Produce concise, correct, idiomatic replacement code and a short migration note. " +
	"Prefer the standard library; never introduce a new third-party dependency. " +
	"If the replacement cannot fully cover a real use case, say so explicitly."

func defaultManifest(e ecosystem.Ecosystem) string {
	switch e {
	case ecosystem.NPM:
		return "package.json"
	case ecosystem.PyPI:
		return "requirements.txt"
	case ecosystem.Cargo:
		return "Cargo.toml"
	case ecosystem.Go:
		return "go.mod"
	}
	return ""
}
