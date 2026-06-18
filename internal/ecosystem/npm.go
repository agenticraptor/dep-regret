package ecosystem

import (
	"encoding/json"
	"sort"
)

// packageJSON is the subset of package.json we care about.
type packageJSON struct {
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
}

// parsePackageJSON extracts dependencies from a package.json file.
func parsePackageJSON(data []byte, manifest string) []Dependency {
	var pj packageJSON
	if err := json.Unmarshal(data, &pj); err != nil {
		return nil
	}
	var deps []Dependency
	add := func(m map[string]string, dev bool) {
		names := make([]string, 0, len(m))
		for name := range m {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			deps = append(deps, Dependency{
				Name:      name,
				Version:   cleanNPMVersion(m[name]),
				Ecosystem: NPM,
				Dev:       dev,
				Manifest:  manifest,
			})
		}
	}
	add(pj.Dependencies, false)
	add(pj.DevDependencies, true)
	add(pj.OptionalDependencies, true)
	add(pj.PeerDependencies, true)
	return deps
}

// cleanNPMVersion trims common range prefixes so we have something to query a
// registry with. We keep it conservative: only strip leading ^ and ~.
func cleanNPMVersion(v string) string {
	if len(v) > 0 && (v[0] == '^' || v[0] == '~' || v[0] == '=') {
		return v[1:]
	}
	return v
}
