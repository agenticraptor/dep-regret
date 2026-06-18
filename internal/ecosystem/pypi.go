package ecosystem

import (
	"strings"
)

// parseRequirementsTxt parses a pip requirements.txt file. It handles the
// common cases (name, name==1.2.3, name>=1.0, extras, environment markers,
// comments) and ignores directives like -r/-e/--hash and URLs.
func parseRequirementsTxt(data []byte, manifest string) []Dependency {
	var deps []Dependency
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Strip inline comments.
		if i := strings.Index(line, " #"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		// Skip pip directives and direct URLs / editable installs.
		if strings.HasPrefix(line, "-") || strings.Contains(line, "://") {
			continue
		}
		name, version := splitRequirement(line)
		if name == "" {
			continue
		}
		deps = append(deps, Dependency{
			Name:      name,
			Version:   version,
			Ecosystem: PyPI,
			Manifest:  manifest,
		})
	}
	return deps
}

// splitRequirement turns "requests[security]>=2.0 ; python_version<'3.9'" into
// ("requests", "2.0").
func splitRequirement(line string) (name, version string) {
	// Drop environment markers.
	if i := strings.Index(line, ";"); i >= 0 {
		line = line[:i]
	}
	line = strings.TrimSpace(line)
	// Drop extras: requests[security] -> requests.
	if i := strings.Index(line, "["); i >= 0 {
		if j := strings.Index(line, "]"); j > i {
			line = line[:i] + line[j+1:]
		}
	}
	// Find the first version operator.
	ops := []string{"===", "==", ">=", "<=", "~=", "!=", ">", "<"}
	cut := len(line)
	for _, op := range ops {
		if i := strings.Index(line, op); i >= 0 && i < cut {
			cut = i
		}
	}
	name = strings.TrimSpace(line[:cut])
	if cut < len(line) {
		v := line[cut:]
		v = strings.TrimLeft(v, "=<>!~ ")
		if i := strings.IndexAny(v, ", "); i >= 0 {
			v = v[:i]
		}
		version = strings.TrimSpace(v)
	}
	return normalizePyName(name), version
}

// parsePyProject extracts dependencies from a pyproject.toml file, supporting
// both PEP 621 ([project] dependencies = [...]) and Poetry
// ([tool.poetry.dependencies]).
func parsePyProject(data []byte, manifest string) []Dependency {
	text := string(data)
	var deps []Dependency
	seen := map[string]bool{}
	add := func(name, version string, dev bool) {
		name = normalizePyName(name)
		if name == "" || name == "python" || seen[name] {
			return
		}
		seen[name] = true
		deps = append(deps, Dependency{
			Name:      name,
			Version:   version,
			Ecosystem: PyPI,
			Dev:       dev,
			Manifest:  manifest,
		})
	}

	// PEP 621: dependencies = ["requests>=2", "rich"] and
	// [project.optional-dependencies] groups.
	for _, item := range extractTOMLArray(text, "dependencies") {
		name, version := splitRequirement(item)
		add(name, version, false)
	}

	// Poetry tables: [tool.poetry.dependencies] / .group.dev.dependencies.
	for _, tbl := range []struct {
		header string
		dev    bool
	}{
		{"[tool.poetry.dependencies]", false},
		{"[tool.poetry.dev-dependencies]", true},
		{"[tool.poetry.group.dev.dependencies]", true},
	} {
		for name, version := range tomlTable(text, tbl.header) {
			add(name, version, tbl.dev)
		}
	}
	return deps
}

// NormalizeName canonicalizes a package name for matching against the knowledge
// base and registry data. PyPI names follow PEP 503; everything else is simply
// lower-cased.
func NormalizeName(e Ecosystem, name string) string {
	if e == PyPI {
		return normalizePyName(name)
	}
	return strings.ToLower(strings.TrimSpace(name))
}

// normalizePyName lower-cases and canonicalizes a PyPI name (PEP 503).
func normalizePyName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Trim(name, `"'`)
	name = strings.ToLower(name)
	name = strings.NewReplacer("_", "-", ".", "-").Replace(name)
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}
	return name
}
