// Package ecosystem detects package ecosystems and parses their manifest files
// into a uniform list of dependencies.
//
// All parsing is intentionally tolerant: a malformed entry is skipped rather
// than failing the whole scan. dep-regret would rather give you a partial,
// useful answer than crash on one weird line.
package ecosystem

import (
	"os"
	"path/filepath"
	"sort"
)

// Ecosystem identifies a package manager / language ecosystem.
type Ecosystem string

// The ecosystems dep-regret understands.
const (
	NPM   Ecosystem = "npm"
	PyPI  Ecosystem = "pypi"
	Cargo Ecosystem = "cargo"
	Go    Ecosystem = "go"
)

// All returns every supported ecosystem, in a stable order.
func All() []Ecosystem { return []Ecosystem{NPM, PyPI, Cargo, Go} }

// Valid reports whether e is a known ecosystem.
func (e Ecosystem) Valid() bool {
	switch e {
	case NPM, PyPI, Cargo, Go:
		return true
	}
	return false
}

// Display returns a human-friendly name for the ecosystem.
func (e Ecosystem) Display() string {
	switch e {
	case NPM:
		return "npm"
	case PyPI:
		return "PyPI"
	case Cargo:
		return "Cargo"
	case Go:
		return "Go"
	}
	return string(e)
}

// InstallHint returns the canonical "how you'd add a package" command, used in
// guidance messages.
func (e Ecosystem) InstallHint(pkg string) string {
	switch e {
	case NPM:
		return "npm install " + pkg
	case PyPI:
		return "pip install " + pkg
	case Cargo:
		return "cargo add " + pkg
	case Go:
		return "go get " + pkg
	}
	return pkg
}

// Dependency is a single declared dependency, normalized across ecosystems.
type Dependency struct {
	Name      string    `json:"name"`
	Version   string    `json:"version,omitempty"` // constraint as written, may be empty
	Ecosystem Ecosystem `json:"ecosystem"`
	Dev       bool      `json:"dev,omitempty"`      // dev/optional/build dependency
	Indirect  bool      `json:"indirect,omitempty"` // transitive (Go // indirect)
	Manifest  string    `json:"manifest"`           // file it was parsed from
}

// manifestNames maps each ecosystem to the manifest filenames we look for.
var manifestNames = map[Ecosystem][]string{
	NPM:   {"package.json"},
	PyPI:  {"requirements.txt", "pyproject.toml"},
	Cargo: {"Cargo.toml"},
	Go:    {"go.mod"},
}

// Detect returns the ecosystems whose manifest files are present in dir, in a
// stable order.
func Detect(dir string) []Ecosystem {
	var found []Ecosystem
	for _, e := range All() {
		for _, name := range manifestNames[e] {
			if fileExists(filepath.Join(dir, name)) {
				found = append(found, e)
				break
			}
		}
	}
	return found
}

// ParseDir parses every manifest found in dir and returns the combined,
// de-duplicated dependency list. Missing manifests are simply skipped.
func ParseDir(dir string) ([]Dependency, error) {
	var deps []Dependency
	for _, e := range Detect(dir) {
		for _, name := range manifestNames[e] {
			path := filepath.Join(dir, name)
			if !fileExists(path) {
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			parsed := parseManifest(e, name, data)
			deps = append(deps, parsed...)
		}
	}
	return dedupe(deps), nil
}

// parseManifest dispatches to the per-ecosystem parser.
func parseManifest(e Ecosystem, name string, data []byte) []Dependency {
	switch e {
	case NPM:
		return parsePackageJSON(data, name)
	case PyPI:
		if name == "pyproject.toml" {
			return parsePyProject(data, name)
		}
		return parseRequirementsTxt(data, name)
	case Cargo:
		return parseCargoToml(data, name)
	case Go:
		return parseGoMod(data, name)
	}
	return nil
}

// dedupe collapses duplicate (ecosystem, name) pairs, preferring direct over
// indirect and runtime over dev. The first non-empty version wins.
func dedupe(in []Dependency) []Dependency {
	type key struct {
		e Ecosystem
		n string
	}
	idx := map[key]int{}
	var out []Dependency
	for _, d := range in {
		if d.Name == "" {
			continue
		}
		k := key{d.Ecosystem, d.Name}
		if i, ok := idx[k]; ok {
			// Merge: keep the "more important" classification.
			if !d.Dev {
				out[i].Dev = false
			}
			if !d.Indirect {
				out[i].Indirect = false
			}
			if out[i].Version == "" && d.Version != "" {
				out[i].Version = d.Version
			}
			continue
		}
		idx[k] = len(out)
		out = append(out, d)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Ecosystem != out[j].Ecosystem {
			return out[i].Ecosystem < out[j].Ecosystem
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
