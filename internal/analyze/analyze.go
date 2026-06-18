// Package analyze turns a dependency plus optional registry data into a
// deterministic "regret" verdict: a 0-100 score, a recommendation, and the
// reasons behind it.
//
// The scoring is intentionally simple and explainable — no magic, no model.
// Given the same inputs it always returns the same result, which is what makes
// the headline number ("you could save ~38 MB") trustworthy and reproducible.
package analyze

import (
	"fmt"
	"sort"

	"github.com/agenticraptor/dep-regret/internal/ecosystem"
	"github.com/agenticraptor/dep-regret/internal/knowledge"
	"github.com/agenticraptor/dep-regret/internal/registry"
)

// Verdict is the headline recommendation for a dependency.
type Verdict string

// Verdicts, from least to most regret.
const (
	VerdictKeep       Verdict = "KEEP"
	VerdictReview     Verdict = "REVIEW"
	VerdictReconsider Verdict = "RECONSIDER"
	VerdictRegret     Verdict = "REGRET"
)

// Score band thresholds.
const (
	thresholdReview     = 25
	thresholdReconsider = 45
	thresholdRegret     = 70
)

// Finding is the full analysis of one dependency.
type Finding struct {
	Dependency  ecosystem.Dependency `json:"dependency"`
	Score       int                  `json:"score"` // 0-100, higher = more regret
	Verdict     Verdict              `json:"verdict"`
	SizeMB      float64              `json:"size_mb"`
	SizeKnown   bool                 `json:"size_known"`
	SizeSource  string               `json:"size_source"`
	DirectDeps  int                  `json:"direct_deps"` // -1 if unknown
	HasKB       bool                 `json:"has_knowledge"`
	Category    knowledge.Category   `json:"category,omitempty"`
	Replacement string               `json:"replacement,omitempty"`
	Since       string               `json:"since,omitempty"`
	DIYLines    int                  `json:"diy_lines,omitempty"`
	Inlineable  bool                 `json:"inlineable"`
	Reasons     []string             `json:"reasons"`
}

// Analyze scores a single dependency. info may have OK=false (no registry
// data), in which case sizes fall back to the embedded knowledge base.
func Analyze(dep ecosystem.Dependency, info registry.Info) Finding {
	f := Finding{Dependency: dep, DirectDeps: -1, Verdict: VerdictKeep}

	entry, hasKB := knowledge.Lookup(dep.Ecosystem, dep.Name)
	f.HasKB = hasKB

	// Resolve size: prefer live registry data, fall back to the curated estimate.
	switch {
	case info.OK && info.SizeMB > 0:
		f.SizeMB, f.SizeKnown, f.SizeSource = info.SizeMB, true, info.Source
	case hasKB && entry.ApproxSizeMB > 0:
		f.SizeMB, f.SizeKnown, f.SizeSource = entry.ApproxSizeMB, true, "estimate"
	}
	if info.OK && info.DirectDeps >= 0 {
		f.DirectDeps = info.DirectDeps
	}

	score := 0
	if hasKB {
		f.Category = entry.Category
		f.Replacement = entry.Replacement
		f.Since = entry.Since
		f.DIYLines = entry.DIYLines
		f.Inlineable = entry.Replacement != ""
		score += categoryBase(entry.Category)
		f.Reasons = append(f.Reasons, kbReason(entry))
	}

	// A registry-reported deprecation matters even without a curated entry.
	if info.OK && info.Deprecated {
		if !hasKB || entry.Category != knowledge.CategoryDeprecated {
			score += 40
			f.Reasons = append(f.Reasons, "The registry marks this package as deprecated.")
		}
	}

	// Size contribution: capped so a single huge package can't dominate.
	if f.SizeKnown && f.SizeMB > 0 {
		score += int(min(30.0, f.SizeMB*3.0))
		f.Reasons = append(f.Reasons, fmt.Sprintf("Adds ~%s to your install.", FormatSize(f.SizeMB)))
	}

	// Dependency-count contribution.
	if f.DirectDeps > 0 {
		score += int(min(15.0, float64(f.DirectDeps)))
		f.Reasons = append(f.Reasons, fmt.Sprintf("Pulls in %d direct %s.", f.DirectDeps, plural(f.DirectDeps, "dependency", "dependencies")))
	}

	if score > 100 {
		score = 100
	}
	f.Score = score
	f.Verdict = verdictFor(score)
	return f
}

func categoryBase(c knowledge.Category) int {
	switch c {
	case knowledge.CategoryMicro:
		return 60
	case knowledge.CategoryHasStdlib:
		return 55
	case knowledge.CategoryDeprecated:
		return 45
	case knowledge.CategoryHeavyweight:
		return 25
	}
	return 0
}

func kbReason(e knowledge.Entry) string {
	switch e.Category {
	case knowledge.CategoryMicro:
		if e.DIYLines > 0 {
			return fmt.Sprintf("Micro-package: about %d %s of your own code replaces it (%s).",
				e.DIYLines, plural(e.DIYLines, "line", "lines"), e.Replacement)
		}
		return fmt.Sprintf("Micro-package: trivially replaced by %s.", e.Replacement)
	case knowledge.CategoryHasStdlib:
		if e.Since != "" {
			return fmt.Sprintf("A built-in does this: %s (since %s).", e.Replacement, e.Since)
		}
		return fmt.Sprintf("A built-in does this: %s.", e.Replacement)
	case knowledge.CategoryDeprecated:
		return fmt.Sprintf("Deprecated or unmaintained — prefer %s.", e.Replacement)
	case knowledge.CategoryHeavyweight:
		return fmt.Sprintf("Heavyweight — %s covers most use cases.", e.Replacement)
	}
	return e.Note
}

func verdictFor(score int) Verdict {
	switch {
	case score >= thresholdRegret:
		return VerdictRegret
	case score >= thresholdReconsider:
		return VerdictReconsider
	case score >= thresholdReview:
		return VerdictReview
	default:
		return VerdictKeep
	}
}

// Report is the analysis of a whole project (or a set of dependencies).
type Report struct {
	Dir        string                      `json:"dir,omitempty"`
	Ecosystems []ecosystem.Ecosystem       `json:"ecosystems"`
	Findings   []Finding                   `json:"findings"`
	Counts     map[ecosystem.Ecosystem]int `json:"counts"`
	Summary    Summary                     `json:"summary"`
}

// Summary holds the aggregate, quotable numbers.
type Summary struct {
	Total            int     `json:"total"`
	Flagged          int     `json:"flagged"` // anything not KEEP (REVIEW/RECONSIDER/REGRET)
	PotentialSaveMB  float64 `json:"potential_save_mb"`
	PotentialSaveDep int     `json:"potential_save_deps"`
	SizeKnown        bool    `json:"size_known"`
}

// NewReport assembles a sorted Report from findings.
func NewReport(dir string, ecos []ecosystem.Ecosystem, findings []Finding) Report {
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Score != findings[j].Score {
			return findings[i].Score > findings[j].Score
		}
		if findings[i].SizeMB != findings[j].SizeMB {
			return findings[i].SizeMB > findings[j].SizeMB
		}
		return findings[i].Dependency.Name < findings[j].Dependency.Name
	})
	counts := map[ecosystem.Ecosystem]int{}
	var sum Summary
	sum.Total = len(findings)
	for _, f := range findings {
		counts[f.Dependency.Ecosystem]++
		if f.Verdict != VerdictKeep {
			sum.Flagged++
			sum.PotentialSaveMB += f.SizeMB
			if f.SizeMB > 0 {
				sum.SizeKnown = true
			}
			if f.DirectDeps > 0 {
				sum.PotentialSaveDep += f.DirectDeps
			}
		}
	}
	return Report{Dir: dir, Ecosystems: ecos, Findings: findings, Counts: counts, Summary: sum}
}

// FormatSize renders a size in MB as a human string (KB below 1 MB).
func FormatSize(mb float64) string {
	if mb <= 0 {
		return "unknown size"
	}
	if mb < 1 {
		return fmt.Sprintf("%.0f KB", mb*1000)
	}
	return fmt.Sprintf("%.1f MB", mb)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
