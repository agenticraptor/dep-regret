package ecosystem

import "strings"

// parseGoMod extracts required modules from a go.mod file. It handles both the
// block form `require ( ... )` and single-line `require x v1.2.3`, and flags
// modules marked `// indirect`.
func parseGoMod(data []byte, manifest string) []Dependency {
	var deps []Dependency
	inBlock := false
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		switch {
		case strings.HasPrefix(line, "require ("):
			inBlock = true
			continue
		case inBlock && line == ")":
			inBlock = false
			continue
		case strings.HasPrefix(line, "require "):
			if d, ok := parseGoRequire(strings.TrimPrefix(line, "require "), manifest); ok {
				deps = append(deps, d)
			}
		case inBlock:
			if d, ok := parseGoRequire(line, manifest); ok {
				deps = append(deps, d)
			}
		}
	}
	return deps
}

// parseGoRequire parses a single "module version // indirect" entry.
func parseGoRequire(line, manifest string) (Dependency, bool) {
	indirect := strings.Contains(line, "// indirect")
	if i := strings.Index(line, "//"); i >= 0 {
		line = strings.TrimSpace(line[:i])
	}
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return Dependency{}, false
	}
	return Dependency{
		Name:      fields[0],
		Version:   strings.TrimPrefix(fields[1], "v"),
		Ecosystem: Go,
		Indirect:  indirect,
		Manifest:  manifest,
	}, true
}
