package render

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/agenticraptor/dep-regret/internal/analyze"
	"github.com/agenticraptor/dep-regret/internal/ecosystem"
)

func sampleReport() analyze.Report {
	findings := []analyze.Finding{
		{
			Dependency: ecosystem.Dependency{Name: "request", Ecosystem: ecosystem.NPM},
			Score:      80, Verdict: analyze.VerdictRegret, SizeMB: 4, SizeKnown: true,
			Replacement: "fetch()", Inlineable: true, Reasons: []string{"deprecated"},
		},
		{
			Dependency: ecosystem.Dependency{Name: "express", Ecosystem: ecosystem.NPM},
			Score:      0, Verdict: analyze.VerdictKeep,
		},
	}
	return analyze.NewReport("/tmp/proj", []ecosystem.Ecosystem{ecosystem.NPM}, findings)
}

func TestReportJSONIsValid(t *testing.T) {
	var buf bytes.Buffer
	if err := Report(&buf, sampleReport(), Options{Format: FormatJSON}); err != nil {
		t.Fatal(err)
	}
	var parsed analyze.Report
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if parsed.Summary.Total != 2 || parsed.Summary.Flagged != 1 {
		t.Errorf("round-tripped summary wrong: %+v", parsed.Summary)
	}
}

func TestReportMarkdownHasTable(t *testing.T) {
	var buf bytes.Buffer
	if err := Report(&buf, sampleReport(), Options{Format: FormatMarkdown}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "| Verdict | Package |") {
		t.Errorf("markdown should contain a table header:\n%s", out)
	}
	if !strings.Contains(out, "`request`") {
		t.Errorf("markdown should list the package:\n%s", out)
	}
}

func TestReportPlainHasVerdictAndSavings(t *testing.T) {
	var buf bytes.Buffer
	if err := Report(&buf, sampleReport(), Options{Format: FormatPlain}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "REGRET") {
		t.Errorf("plain output should contain the REGRET verdict:\n%s", out)
	}
	if !strings.Contains(out, "You could save") {
		t.Errorf("plain output should contain the savings line:\n%s", out)
	}
}

func TestPlainHasNoANSI(t *testing.T) {
	var buf bytes.Buffer
	_ = Report(&buf, sampleReport(), Options{Format: FormatPlain})
	if strings.Contains(buf.String(), "\x1b[") {
		t.Error("plain output must not contain ANSI escape codes")
	}
}

func TestColorEnabledEmitsANSI(t *testing.T) {
	var buf bytes.Buffer
	_ = Report(&buf, sampleReport(), Options{Format: FormatTerm, Color: true})
	if !strings.Contains(buf.String(), "\x1b[") {
		t.Error("colored terminal output should contain ANSI escape codes")
	}
}

func TestEmptyReport(t *testing.T) {
	var buf bytes.Buffer
	empty := analyze.NewReport("/tmp/x", nil, nil)
	if err := Report(&buf, empty, Options{Format: FormatPlain}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "No dependencies") {
		t.Errorf("expected an empty-state message:\n%s", buf.String())
	}
}

func TestFindingJSON(t *testing.T) {
	var buf bytes.Buffer
	f := analyze.Finding{
		Dependency: ecosystem.Dependency{Name: "moment", Ecosystem: ecosystem.NPM},
		Score:      40, Verdict: analyze.VerdictReview,
	}
	if err := Finding(&buf, f, Options{Format: FormatJSON}); err != nil {
		t.Fatal(err)
	}
	var parsed analyze.Finding
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("finding JSON invalid: %v", err)
	}
	if parsed.Verdict != analyze.VerdictReview {
		t.Errorf("round-trip verdict: got %s", parsed.Verdict)
	}
}

func TestVisibleWidth(t *testing.T) {
	colored := "\x1b[1;91mREGRET\x1b[0m"
	if got := visibleWidth(colored); got != 6 {
		t.Errorf("visibleWidth should ignore ANSI; want 6, got %d", got)
	}
}

func TestPadAndTruncate(t *testing.T) {
	if got := pad("ab", 5); got != "ab   " {
		t.Errorf("pad: got %q", got)
	}
	if got := lpad("ab", 5); got != "   ab" {
		t.Errorf("lpad: got %q", got)
	}
	if got := truncatePlain("abcdef", 4); got != "abc…" {
		t.Errorf("truncatePlain: got %q", got)
	}
}
