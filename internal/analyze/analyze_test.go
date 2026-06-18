package analyze

import (
	"testing"

	"github.com/agenticraptor/dep-regret/internal/ecosystem"
	"github.com/agenticraptor/dep-regret/internal/registry"
)

func dep(name string, e ecosystem.Ecosystem) ecosystem.Dependency {
	return ecosystem.Dependency{Name: name, Ecosystem: e}
}

func offline() registry.Info { return registry.Info{DirectDeps: -1} }

func TestVerdictsOfflineFromKB(t *testing.T) {
	cases := []struct {
		name string
		eco  ecosystem.Ecosystem
		want Verdict
	}{
		{"is-odd", ecosystem.NPM, VerdictReconsider},   // micro (60)
		{"left-pad", ecosystem.NPM, VerdictReconsider}, // has_stdlib (55)
		{"request", ecosystem.NPM, VerdictReconsider},  // deprecated (45) + size estimate
		{"moment", ecosystem.NPM, VerdictReview},       // heavyweight (25) + size estimate
	}
	for _, c := range cases {
		f := Analyze(dep(c.name, c.eco), offline())
		if f.Verdict != c.want {
			t.Errorf("%s: want %s, got %s (score %d)", c.name, c.want, f.Verdict, f.Score)
		}
		if !f.HasKB {
			t.Errorf("%s: expected a knowledge-base hit", c.name)
		}
		if !f.Inlineable {
			t.Errorf("%s: expected inlineable", c.name)
		}
	}
}

func TestUnknownPackageIsKeep(t *testing.T) {
	f := Analyze(dep("some-unknown-package-xyz", ecosystem.NPM), offline())
	if f.Verdict != VerdictKeep {
		t.Errorf("unknown package: want KEEP, got %s (score %d)", f.Verdict, f.Score)
	}
	if f.Score != 0 {
		t.Errorf("unknown package with no size: want score 0, got %d", f.Score)
	}
	if f.HasKB || f.Inlineable {
		t.Errorf("unknown package should not be KB-backed or inlineable")
	}
}

func TestRegistryDeprecationEscalates(t *testing.T) {
	// left-pad is has_stdlib (55); a live deprecation flag should push it to REGRET.
	info := registry.Info{OK: true, SizeMB: 0.01, DirectDeps: 0, Deprecated: true, Source: "npm"}
	f := Analyze(dep("left-pad", ecosystem.NPM), info)
	if f.Verdict != VerdictRegret {
		t.Errorf("want REGRET after registry deprecation, got %s (score %d)", f.Verdict, f.Score)
	}
}

func TestSizeAndDepsFlagNonKBPackage(t *testing.T) {
	// express isn't in the KB, but a big install with many deps should still flag.
	info := registry.Info{OK: true, SizeMB: 10, DirectDeps: 30, Source: "npm"}
	f := Analyze(dep("express", ecosystem.NPM), info)
	if f.Score != 45 { // 30 (size cap) + 15 (deps cap)
		t.Errorf("want score 45 (size+deps caps), got %d", f.Score)
	}
	if f.Verdict != VerdictReconsider {
		t.Errorf("want RECONSIDER, got %s", f.Verdict)
	}
}

func TestLiveSizeOverridesEstimate(t *testing.T) {
	info := registry.Info{OK: true, SizeMB: 2.0, DirectDeps: 1, Source: "npm"}
	f := Analyze(dep("moment", ecosystem.NPM), info)
	if !f.SizeKnown || f.SizeSource != "npm" {
		t.Errorf("expected live size source, got known=%v source=%q", f.SizeKnown, f.SizeSource)
	}
	if f.SizeMB != 2.0 {
		t.Errorf("expected live size 2.0, got %v", f.SizeMB)
	}
}

func TestNewReportSortingAndSummary(t *testing.T) {
	findings := []Finding{
		{Dependency: dep("keepme", ecosystem.NPM), Score: 0, Verdict: VerdictKeep},
		{Dependency: dep("big", ecosystem.NPM), Score: 80, Verdict: VerdictRegret, SizeMB: 4, SizeKnown: true, DirectDeps: 10},
		{Dependency: dep("mid", ecosystem.NPM), Score: 50, Verdict: VerdictReconsider, SizeMB: 1, SizeKnown: true, DirectDeps: 2},
	}
	r := NewReport("/tmp/x", []ecosystem.Ecosystem{ecosystem.NPM}, findings)
	if r.Findings[0].Dependency.Name != "big" {
		t.Errorf("expected highest score first, got %s", r.Findings[0].Dependency.Name)
	}
	if r.Summary.Total != 3 || r.Summary.Flagged != 2 {
		t.Errorf("summary counts: total=%d flagged=%d", r.Summary.Total, r.Summary.Flagged)
	}
	if r.Summary.PotentialSaveMB != 5 {
		t.Errorf("potential save MB: want 5, got %v", r.Summary.PotentialSaveMB)
	}
	if r.Summary.PotentialSaveDep != 12 {
		t.Errorf("potential save deps: want 12, got %d", r.Summary.PotentialSaveDep)
	}
}

func TestFormatSize(t *testing.T) {
	cases := map[float64]string{
		0:    "unknown size",
		0.01: "10 KB",
		4.4:  "4.4 MB",
	}
	for in, want := range cases {
		if got := FormatSize(in); got != want {
			t.Errorf("FormatSize(%v): want %q, got %q", in, want, got)
		}
	}
}

func TestScoreNeverExceeds100(t *testing.T) {
	info := registry.Info{OK: true, SizeMB: 100, DirectDeps: 500, Deprecated: true, Source: "npm"}
	f := Analyze(dep("request", ecosystem.NPM), info)
	if f.Score > 100 {
		t.Errorf("score should be capped at 100, got %d", f.Score)
	}
}
