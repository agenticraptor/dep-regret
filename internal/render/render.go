// Package render formats analysis results for the terminal, Markdown, JSON, or
// plain text. Color is applied without any third-party library: dep-regret
// writes ANSI escapes directly and detects a TTY through the standard library.
package render

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/agenticraptor/dep-regret/internal/analyze"
)

// Format identifiers.
const (
	FormatTerm     = "term"
	FormatMarkdown = "markdown"
	FormatJSON     = "json"
	FormatPlain    = "plain"
)

// Options controls rendering.
type Options struct {
	Format string
	Color  bool
}

// IsTerminal reports whether f is attached to a character device (a TTY).
func IsTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// Report renders a whole-project report.
func Report(w io.Writer, r analyze.Report, o Options) error {
	switch o.Format {
	case FormatJSON:
		return writeJSON(w, r)
	case FormatMarkdown:
		return reportMarkdown(w, r)
	case FormatPlain:
		return reportText(w, r, palette{})
	default:
		return reportText(w, r, newPalette(o.Color))
	}
}

// Finding renders a single dependency's analysis.
func Finding(w io.Writer, f analyze.Finding, o Options) error {
	switch o.Format {
	case FormatJSON:
		return writeJSON(w, f)
	case FormatMarkdown:
		return findingMarkdown(w, f)
	case FormatPlain:
		return findingText(w, f, palette{})
	default:
		return findingText(w, f, newPalette(o.Color))
	}
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// --- terminal / plain ---

func reportText(w io.Writer, r analyze.Report, p palette) error {
	fmt.Fprintf(w, "%s %s\n", p.bold("dep-regret"), p.dim("· "+displayDir(r.Dir)))
	fmt.Fprintf(w, "%s\n\n", p.dim(ecosystemLine(r)))

	if len(r.Findings) == 0 {
		fmt.Fprintln(w, p.dim("  No dependencies found to analyze."))
		return nil
	}

	for _, f := range r.Findings {
		name := f.Dependency.Name
		if f.Dependency.Ecosystem != "" {
			name = fmt.Sprintf("%s %s", name, p.dim("("+f.Dependency.Ecosystem.Display()+")"))
		}
		fmt.Fprintf(w, "  %s  %s  %s  %s %s\n",
			p.verdict(f.Verdict, pad(string(f.Verdict), 10)),
			padVisible(name, 30, p),
			lpad(sizeCell(f), 9),
			p.dim("▸"),
			shortReplacement(f),
		)
	}

	fmt.Fprintf(w, "\n  %s\n", p.dim(strings.Repeat("─", 52)))
	for _, line := range summaryLines(r) {
		fmt.Fprintf(w, "  %s\n", line(p))
	}

	if top, ok := topInlineable(r); ok {
		fmt.Fprintf(w, "\n  %s\n", p.dim(fmt.Sprintf("Run `dep-regret inline %s` for an agent-ready prompt to remove it.", top)))
	}
	return nil
}

func findingText(w io.Writer, f analyze.Finding, p palette) error {
	fmt.Fprintf(w, "\n%s %s\n\n", p.bold(f.Dependency.Name), p.dim("("+f.Dependency.Ecosystem.Display()+")"))
	fmt.Fprintf(w, "  Verdict   %s  %s\n", p.verdict(f.Verdict, string(f.Verdict)), p.dim(fmt.Sprintf("(regret score %d/100)", f.Score)))
	fmt.Fprintf(w, "  Size      %s\n", sizeCell(f))
	if f.DirectDeps >= 0 {
		fmt.Fprintf(w, "  Deps      %d direct\n", f.DirectDeps)
	}
	if f.Replacement != "" {
		since := ""
		if f.Since != "" {
			since = p.dim("  (since " + f.Since + ")")
		}
		fmt.Fprintf(w, "  Replace   %s%s\n", f.Replacement, since)
	}
	if len(f.Reasons) > 0 {
		fmt.Fprintf(w, "\n  %s\n", p.bold("Why"))
		for _, r := range f.Reasons {
			fmt.Fprintf(w, "    • %s\n", r)
		}
	}
	if f.Verdict == analyze.VerdictKeep && len(f.Reasons) == 0 {
		msg := "No known concerns — this looks like a reasonable dependency."
		if !f.HasKB {
			msg = "Not in dep-regret's knowledge base, and nothing stands out. Looks reasonable."
		}
		fmt.Fprintf(w, "\n  %s\n", p.dim(msg))
	}
	if f.Inlineable {
		fmt.Fprintf(w, "\n  %s\n", p.dim(fmt.Sprintf("→ dep-regret inline %s", f.Dependency.Name)))
	}
	return nil
}

// --- markdown ---

func reportMarkdown(w io.Writer, r analyze.Report) error {
	fmt.Fprintf(w, "# dep-regret report\n\n")
	if r.Dir != "" {
		fmt.Fprintf(w, "**Project:** `%s`  \n", displayDir(r.Dir))
	}
	fmt.Fprintf(w, "**Scope:** %s\n\n", ecosystemLine(r))

	if len(r.Findings) == 0 {
		fmt.Fprintln(w, "_No dependencies found to analyze._")
		return nil
	}

	fmt.Fprintln(w, "| Verdict | Package | Ecosystem | Size | Score | Replace with |")
	fmt.Fprintln(w, "|---------|---------|-----------|-----:|------:|--------------|")
	for _, f := range r.Findings {
		fmt.Fprintf(w, "| %s | `%s` | %s | %s | %d | %s |\n",
			f.Verdict, f.Dependency.Name, f.Dependency.Ecosystem.Display(),
			sizeCell(f), f.Score, mdEscape(shortReplacementPlain(f)))
	}

	s := r.Summary
	fmt.Fprintf(w, "\n**Summary:** %d dependencies, %d flagged.", s.Total, s.Flagged)
	if s.SizeKnown && s.PotentialSaveMB > 0 {
		fmt.Fprintf(w, " You could save ~%s", analyze.FormatSize(s.PotentialSaveMB))
		if s.PotentialSaveDep > 0 {
			fmt.Fprintf(w, " and %d %s", s.PotentialSaveDep, plural(s.PotentialSaveDep, "dependency", "dependencies"))
		}
		fmt.Fprint(w, " by inlining the flagged packages.")
	}
	fmt.Fprintln(w)
	return nil
}

func findingMarkdown(w io.Writer, f analyze.Finding) error {
	fmt.Fprintf(w, "## `%s` (%s) — %s\n\n", f.Dependency.Name, f.Dependency.Ecosystem.Display(), f.Verdict)
	fmt.Fprintf(w, "- **Regret score:** %d/100\n", f.Score)
	fmt.Fprintf(w, "- **Size:** %s\n", sizeCell(f))
	if f.DirectDeps >= 0 {
		fmt.Fprintf(w, "- **Direct dependencies:** %d\n", f.DirectDeps)
	}
	if f.Replacement != "" {
		fmt.Fprintf(w, "- **Replace with:** %s", f.Replacement)
		if f.Since != "" {
			fmt.Fprintf(w, " (since %s)", f.Since)
		}
		fmt.Fprintln(w)
	}
	if len(f.Reasons) > 0 {
		fmt.Fprintln(w, "\n**Why:**")
		for _, r := range f.Reasons {
			fmt.Fprintf(w, "- %s\n", r)
		}
	}
	return nil
}

// --- helpers ---

func sizeCell(f analyze.Finding) string {
	if !f.SizeKnown || f.SizeMB <= 0 {
		return "—"
	}
	s := analyze.FormatSize(f.SizeMB)
	if f.SizeSource == "estimate" {
		return "~" + s
	}
	return s
}

func shortReplacement(f analyze.Finding) string {
	return shortReplacementPlain(f)
}

func shortReplacementPlain(f analyze.Finding) string {
	if f.Replacement != "" {
		return truncatePlain(f.Replacement, 44)
	}
	if f.Verdict == analyze.VerdictKeep {
		return "looks reasonable"
	}
	return "review whether you need it"
}

func ecosystemLine(r analyze.Report) string {
	if len(r.Counts) == 0 {
		return fmt.Sprintf("%d dependencies", r.Summary.Total)
	}
	var parts []string
	for _, e := range r.Ecosystems {
		if n, ok := r.Counts[e]; ok {
			parts = append(parts, fmt.Sprintf("%s · %d", e.Display(), n))
		}
	}
	if len(parts) == 0 {
		return fmt.Sprintf("%d dependencies", r.Summary.Total)
	}
	return strings.Join(parts, "   ")
}

// summaryLines returns closures so color can be applied at write time.
func summaryLines(r analyze.Report) []func(palette) string {
	s := r.Summary
	var lines []func(palette) string
	if s.Flagged == 0 {
		lines = append(lines, func(p palette) string {
			return p.bold("Nothing to regret here.") + " Every dependency looks reasonable."
		})
		return lines
	}
	if s.SizeKnown && s.PotentialSaveMB > 0 {
		head := fmt.Sprintf("You could save ~%s", analyze.FormatSize(s.PotentialSaveMB))
		if s.PotentialSaveDep > 0 {
			head += fmt.Sprintf(" and %d %s", s.PotentialSaveDep, plural(s.PotentialSaveDep, "dependency", "dependencies"))
		}
		lines = append(lines, func(p palette) string { return p.bold(head) })
		lines = append(lines, func(p palette) string {
			return fmt.Sprintf("by inlining %d of %d %s.", s.Flagged, s.Total, plural(s.Total, "dependency", "dependencies"))
		})
	} else {
		lines = append(lines, func(p palette) string {
			return p.bold(fmt.Sprintf("%d of %d dependencies are worth reconsidering.", s.Flagged, s.Total))
		})
		lines = append(lines, func(p palette) string {
			return p.dim("(run online for exact size savings — sizes shown are estimates.)")
		})
	}
	return lines
}

func topInlineable(r analyze.Report) (string, bool) {
	for _, f := range r.Findings {
		if f.Inlineable && (f.Verdict == analyze.VerdictRegret || f.Verdict == analyze.VerdictReconsider) {
			return f.Dependency.Name, true
		}
	}
	return "", false
}

func displayDir(dir string) string {
	if dir == "" {
		return "."
	}
	return dir
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
