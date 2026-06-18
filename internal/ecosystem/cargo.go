package ecosystem

// parseCargoToml extracts dependencies from a Cargo.toml manifest. It reads the
// [dependencies], [dev-dependencies] and [build-dependencies] tables, handling
// both `name = "1.0"` and `name = { version = "1.0", ... }` forms.
func parseCargoToml(data []byte, manifest string) []Dependency {
	text := string(data)
	var deps []Dependency
	for _, tbl := range []struct {
		header string
		dev    bool
	}{
		{"[dependencies]", false},
		{"[dev-dependencies]", true},
		{"[build-dependencies]", true},
	} {
		for name, version := range tomlTable(text, tbl.header) {
			if name == "" {
				continue
			}
			deps = append(deps, Dependency{
				Name:      name,
				Version:   version,
				Ecosystem: Cargo,
				Dev:       tbl.dev,
				Manifest:  manifest,
			})
		}
	}
	return deps
}
