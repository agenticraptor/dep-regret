// Package inline turns a finding into an agent-ready instruction for replacing a
// dependency with vendored or native code.
//
// This is the offline half of "inline it instead": it produces a precise prompt
// you can paste straight into Claude Code, Cursor, or any coding agent. No API
// key required. The LLM half (internal/llm) is optional and only used when you
// ask dep-regret to draft the replacement itself.
package inline

import (
	"fmt"
	"strings"

	"github.com/agenticraptor/dep-regret/internal/analyze"
)

// Prompt builds a copy-pasteable instruction for a coding agent.
func Prompt(f analyze.Finding) string {
	dep := f.Dependency
	var b strings.Builder

	fmt.Fprintf(&b, "Remove the %s dependency `%s` from this project and replace it with %s.\n\n",
		dep.Ecosystem.Display(), dep.Name, replacementPhrase(f))

	b.WriteString("Context:\n")
	if f.Replacement != "" {
		fmt.Fprintf(&b, "- Preferred replacement: %s", f.Replacement)
		if f.Since != "" {
			fmt.Fprintf(&b, " (available since %s)", f.Since)
		}
		b.WriteString(".\n")
	}
	if f.SizeKnown && f.SizeMB > 0 {
		fmt.Fprintf(&b, "- Removing it saves about %s of install size", analyze.FormatSize(f.SizeMB))
		if f.DirectDeps > 0 {
			fmt.Fprintf(&b, " and %d direct %s", f.DirectDeps, plural(f.DirectDeps, "dependency", "dependencies"))
		}
		b.WriteString(".\n")
	}
	if f.DIYLines > 0 {
		fmt.Fprintf(&b, "- The equivalent is roughly %d %s of code.\n", f.DIYLines, plural(f.DIYLines, "line", "lines"))
	}

	b.WriteString("\nSteps:\n")
	fmt.Fprintf(&b, "1. Find every place `%s` is imported or used in this codebase.\n", dep.Name)
	fmt.Fprintf(&b, "2. Replace each usage with %s, preserving exact behavior (including edge cases and error handling).\n", replacementPhrase(f))
	fmt.Fprintf(&b, "3. Remove `%s` from %s and update the lockfile.\n", dep.Name, manifestName(f))
	b.WriteString("4. Run the test suite and a build to confirm nothing broke.\n")
	b.WriteString("5. Summarize what changed and the size/dependency savings.\n\n")

	b.WriteString("Constraints:\n")
	b.WriteString("- Do not add any new third-party dependency to do this.\n")
	b.WriteString("- If a usage genuinely needs a feature the replacement lacks, stop and tell me which usage and why, rather than forcing it.\n")

	return b.String()
}

func replacementPhrase(f analyze.Finding) string {
	if f.Replacement != "" {
		return f.Replacement
	}
	return "a small amount of vendored code"
}

func manifestName(f analyze.Finding) string {
	if f.Dependency.Manifest != "" {
		return f.Dependency.Manifest
	}
	return "the project manifest"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
