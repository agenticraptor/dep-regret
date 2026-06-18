package ecosystem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePackageJSON(t *testing.T) {
	data := []byte(`{
		"name": "x",
		"dependencies": {"left-pad": "^1.3.0", "react": "18.0.0"},
		"devDependencies": {"rimraf": "~5.0.0"}
	}`)
	deps := parsePackageJSON(data, "package.json")
	got := map[string]Dependency{}
	for _, d := range deps {
		got[d.Name] = d
	}
	if len(deps) != 3 {
		t.Fatalf("want 3 deps, got %d (%v)", len(deps), deps)
	}
	if got["left-pad"].Version != "1.3.0" {
		t.Errorf("left-pad version: want 1.3.0, got %q", got["left-pad"].Version)
	}
	if !got["rimraf"].Dev {
		t.Errorf("rimraf should be a dev dependency")
	}
	if got["react"].Dev {
		t.Errorf("react should not be a dev dependency")
	}
}

func TestParsePackageJSONInvalid(t *testing.T) {
	if deps := parsePackageJSON([]byte("not json"), "package.json"); deps != nil {
		t.Errorf("invalid JSON should yield nil, got %v", deps)
	}
}

func TestParseRequirementsTxt(t *testing.T) {
	data := []byte(`
# a comment
flask>=3.0
six==1.16.0
requests[security]>=2.31.0 ; python_version >= "3.8"
-e .
https://example.com/pkg.tar.gz
ujson  # inline comment
`)
	deps := parseRequirementsTxt(data, "requirements.txt")
	got := map[string]string{}
	for _, d := range deps {
		got[d.Name] = d.Version
	}
	if len(got) != 4 {
		t.Fatalf("want 4 deps, got %d (%v)", len(got), got)
	}
	if got["requests"] != "2.31.0" {
		t.Errorf("requests version: want 2.31.0, got %q", got["requests"])
	}
	if _, ok := got["six"]; !ok {
		t.Errorf("six should be parsed")
	}
	if _, ok := got["ujson"]; !ok {
		t.Errorf("ujson should be parsed despite inline comment")
	}
}

func TestParsePyProjectPEP621(t *testing.T) {
	data := []byte(`
[project]
name = "x"
dependencies = [
  "requests>=2.0,<3.0",
  "rich",
]
`)
	deps := parsePyProject(data, "pyproject.toml")
	got := map[string]string{}
	for _, d := range deps {
		got[d.Name] = d.Version
	}
	if got["requests"] != "2.0" {
		t.Errorf("requests version: want 2.0 (range comma handled), got %q", got["requests"])
	}
	if _, ok := got["rich"]; !ok {
		t.Errorf("rich should be parsed")
	}
}

func TestParsePyProjectPoetry(t *testing.T) {
	data := []byte(`
[tool.poetry.dependencies]
python = "^3.11"
requests = "^2.31"
pytz = { version = "2024.1" }

[tool.poetry.group.dev.dependencies]
pytest = "^8.0"
`)
	deps := parsePyProject(data, "pyproject.toml")
	got := map[string]Dependency{}
	for _, d := range deps {
		got[d.Name] = d
	}
	if _, ok := got["python"]; ok {
		t.Errorf("python should be excluded")
	}
	if got["requests"].Version != "2.31" {
		t.Errorf("requests version: want 2.31, got %q", got["requests"].Version)
	}
	if got["pytz"].Version != "2024.1" {
		t.Errorf("pytz inline-table version: want 2024.1, got %q", got["pytz"].Version)
	}
	if !got["pytest"].Dev {
		t.Errorf("pytest should be a dev dependency")
	}
}

func TestParseCargoToml(t *testing.T) {
	data := []byte(`
[package]
name = "x"

[dependencies]
serde = { version = "1.0", features = ["derive"] }
lazy_static = "1.4"

[dev-dependencies]
maplit = "1.0"
`)
	deps := parseCargoToml(data, "Cargo.toml")
	got := map[string]Dependency{}
	for _, d := range deps {
		got[d.Name] = d
	}
	if got["serde"].Version != "1.0" {
		t.Errorf("serde inline-table version: want 1.0, got %q", got["serde"].Version)
	}
	if got["lazy_static"].Version != "1.4" {
		t.Errorf("lazy_static version: want 1.4, got %q", got["lazy_static"].Version)
	}
	if !got["maplit"].Dev {
		t.Errorf("maplit should be a dev dependency")
	}
}

func TestParseGoMod(t *testing.T) {
	data := []byte(`module example.com/x

go 1.22

require (
	github.com/pkg/errors v0.9.1
	golang.org/x/sys v0.13.0 // indirect
)

require github.com/spf13/cobra v1.8.0
`)
	deps := parseGoMod(data, "go.mod")
	got := map[string]Dependency{}
	for _, d := range deps {
		got[d.Name] = d
	}
	if got["github.com/pkg/errors"].Version != "0.9.1" {
		t.Errorf("pkg/errors version: want 0.9.1, got %q", got["github.com/pkg/errors"].Version)
	}
	if !got["golang.org/x/sys"].Indirect {
		t.Errorf("x/sys should be marked indirect")
	}
	if _, ok := got["github.com/spf13/cobra"]; !ok {
		t.Errorf("single-line require (cobra) should be parsed")
	}
}

func TestDetectAndParseDir(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "package.json"), `{"dependencies":{"left-pad":"1.0.0"}}`)
	write(t, filepath.Join(dir, "go.mod"), "module x\n\ngo 1.22\n\nrequire github.com/pkg/errors v0.9.1\n")

	ecos := Detect(dir)
	if len(ecos) != 2 {
		t.Fatalf("want 2 ecosystems, got %v", ecos)
	}
	deps, err := ParseDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 2 {
		t.Fatalf("want 2 deps across manifests, got %d (%v)", len(deps), deps)
	}
}

func TestDedupePrefersDirectRuntime(t *testing.T) {
	in := []Dependency{
		{Name: "a", Ecosystem: NPM, Dev: true},
		{Name: "a", Ecosystem: NPM, Dev: false, Version: "1.0"},
	}
	out := dedupe(in)
	if len(out) != 1 {
		t.Fatalf("want 1 after dedupe, got %d", len(out))
	}
	if out[0].Dev {
		t.Errorf("runtime classification should win over dev")
	}
	if out[0].Version != "1.0" {
		t.Errorf("non-empty version should be kept, got %q", out[0].Version)
	}
}

func TestNormalizeName(t *testing.T) {
	if got := NormalizeName(PyPI, "Flask_Login"); got != "flask-login" {
		t.Errorf("PyPI normalize: want flask-login, got %q", got)
	}
	if got := NormalizeName(Go, "GitHub.com/Foo"); got != "github.com/foo" {
		t.Errorf("Go normalize: want lowercased, got %q", got)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
