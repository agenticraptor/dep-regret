package inline

import (
	"strings"
	"testing"

	"github.com/agenticraptor/dep-regret/internal/analyze"
	"github.com/agenticraptor/dep-regret/internal/ecosystem"
)

func TestPromptContainsEssentials(t *testing.T) {
	f := analyze.Finding{
		Dependency:  ecosystem.Dependency{Name: "lodash", Ecosystem: ecosystem.NPM, Manifest: "package.json"},
		Replacement: "native ES methods",
		Since:       "ES2020",
		SizeMB:      1.4,
		SizeKnown:   true,
		DirectDeps:  3,
		DIYLines:    5,
	}
	p := Prompt(f)

	for _, want := range []string{
		"lodash",
		"native ES methods",
		"package.json",
		"1.4 MB",
		"5 lines",
		"Steps:",
		"Do not add any new third-party dependency",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt missing %q\n---\n%s", want, p)
		}
	}
}

func TestPromptWithoutKnowledgeStillWorks(t *testing.T) {
	f := analyze.Finding{
		Dependency: ecosystem.Dependency{Name: "mystery", Ecosystem: ecosystem.PyPI},
	}
	p := Prompt(f)
	if !strings.Contains(p, "mystery") {
		t.Errorf("prompt should still name the package: %s", p)
	}
	if !strings.Contains(p, "vendored code") {
		t.Errorf("prompt should fall back to a generic replacement phrase: %s", p)
	}
}
