package knowledge

import (
	"testing"

	"github.com/agenticraptor/dep-regret/internal/ecosystem"
)

func TestEmbeddedDataLoads(t *testing.T) {
	if Count() == 0 {
		t.Fatal("expected a non-empty embedded knowledge base")
	}
	for _, e := range ecosystem.All() {
		if CountFor(e) == 0 {
			t.Errorf("expected at least one entry for ecosystem %s", e)
		}
	}
}

func TestLookupKnown(t *testing.T) {
	cases := []struct {
		eco  ecosystem.Ecosystem
		name string
		cat  Category
	}{
		{ecosystem.NPM, "left-pad", CategoryHasStdlib},
		{ecosystem.NPM, "is-odd", CategoryMicro},
		{ecosystem.NPM, "request", CategoryDeprecated},
		{ecosystem.NPM, "moment", CategoryHeavyweight},
		{ecosystem.PyPI, "six", CategoryDeprecated},
		{ecosystem.Cargo, "lazy_static", CategoryHasStdlib},
		{ecosystem.Go, "github.com/pkg/errors", CategoryHasStdlib},
	}
	for _, c := range cases {
		e, ok := Lookup(c.eco, c.name)
		if !ok {
			t.Errorf("expected to find %s/%s", c.eco, c.name)
			continue
		}
		if e.Category != c.cat {
			t.Errorf("%s/%s: want category %s, got %s", c.eco, c.name, c.cat, e.Category)
		}
		if e.Replacement == "" {
			t.Errorf("%s/%s: replacement should not be empty", c.eco, c.name)
		}
	}
}

func TestLookupNormalizesPyPIName(t *testing.T) {
	// PyPI names are case- and separator-insensitive (PEP 503).
	if _, ok := Lookup(ecosystem.PyPI, "Python_Dotenv"); !ok {
		t.Error("expected python-dotenv to match its normalized form")
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, ok := Lookup(ecosystem.NPM, "definitely-not-a-real-package-xyz"); ok {
		t.Error("did not expect to find an unknown package")
	}
}

func TestAllEntriesValid(t *testing.T) {
	for _, e := range All() {
		if e.Name == "" {
			t.Error("entry with empty name")
		}
		if !e.Ecosystem.Valid() {
			t.Errorf("%s: invalid ecosystem %q", e.Name, e.Ecosystem)
		}
		switch e.Category {
		case CategoryMicro, CategoryHasStdlib, CategoryDeprecated, CategoryHeavyweight:
		default:
			t.Errorf("%s: invalid category %q", e.Name, e.Category)
		}
		if e.Replacement == "" {
			t.Errorf("%s: empty replacement", e.Name)
		}
		if e.Note == "" {
			t.Errorf("%s: empty note", e.Name)
		}
	}
}
