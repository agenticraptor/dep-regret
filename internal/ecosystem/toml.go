package ecosystem

import "strings"

// This file holds a deliberately tiny, tolerant TOML reader — just enough to
// pull dependency tables and arrays out of Cargo.toml and pyproject.toml.
//
// It is NOT a general TOML parser, and that is on purpose: dep-regret ships with
// zero third-party dependencies, so we do the small amount of scanning we need
// by hand rather than vendoring a full TOML library to read four kinds of line.

// tomlTable returns the key/value pairs inside a single TOML table whose header
// matches exactly (e.g. "[dependencies]"). Values may be bare strings or inline
// tables ({ version = "1.0", ... }); in the latter case the version field is
// extracted when present.
func tomlTable(text, header string) map[string]string {
	out := map[string]string{}
	in := false
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			in = line == header
			continue
		}
		if !in {
			continue
		}
		eq := strings.Index(line, "=")
		if eq < 0 {
			continue
		}
		name := strings.Trim(strings.TrimSpace(line[:eq]), `"'`)
		val := strings.TrimSpace(line[eq+1:])
		if name == "" {
			continue
		}
		if strings.HasPrefix(val, "{") {
			out[name] = trimVerPrefix(tomlInlineVersion(val))
		} else {
			out[name] = trimVerPrefix(strings.Trim(stripInlineComment(val), `"'`))
		}
	}
	return out
}

// tomlInlineVersion pulls the version field out of an inline table such as
// `{ version = "1.0", features = ["x"] }`. Returns "" for git/path deps.
func tomlInlineVersion(val string) string {
	if i := strings.Index(val, "version"); i >= 0 {
		rest := val[i+len("version"):]
		if j := strings.Index(rest, "="); j >= 0 {
			rest = strings.TrimSpace(rest[j+1:])
			return readQuoted(rest)
		}
	}
	return ""
}

// extractTOMLArray finds an assignment `key = [ ... ]` (possibly spanning
// multiple lines) and returns its string items, unquoted. Used for PEP 621
// `dependencies = [...]`.
func extractTOMLArray(text, key string) []string {
	lines := strings.Split(text, "\n")
	var items []string
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, key) {
			continue
		}
		rest := strings.TrimSpace(line[len(key):])
		if !strings.HasPrefix(rest, "=") {
			continue
		}
		rest = strings.TrimSpace(rest[1:])
		if !strings.HasPrefix(rest, "[") {
			continue
		}
		buf := rest[1:]
		for !strings.Contains(buf, "]") && i+1 < len(lines) {
			i++
			buf += "\n" + lines[i]
		}
		if j := strings.Index(buf, "]"); j >= 0 {
			buf = buf[:j]
		}
		for _, part := range splitTOMLItems(buf) {
			part = strings.Trim(strings.TrimSpace(part), `"'`)
			if part != "" {
				items = append(items, part)
			}
		}
	}
	return items
}

// splitTOMLItems splits a comma-separated list while respecting quoted strings,
// so a version range like "foo>=1,<2" is not split at its internal comma.
func splitTOMLItems(s string) []string {
	var items []string
	var cur strings.Builder
	inStr := false
	var q byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			cur.WriteByte(c)
			if c == q {
				inStr = false
			}
			continue
		}
		switch c {
		case '"', '\'':
			inStr = true
			q = c
			cur.WriteByte(c)
		case ',':
			items = append(items, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	if strings.TrimSpace(cur.String()) != "" {
		items = append(items, cur.String())
	}
	return items
}

// readQuoted returns the contents of the first quoted string in s.
func readQuoted(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	q := s[0]
	if q != '"' && q != '\'' {
		return ""
	}
	if j := strings.IndexByte(s[1:], q); j >= 0 {
		return s[1 : 1+j]
	}
	return ""
}

// trimVerPrefix removes common version-range operators from the front of a
// constraint (e.g. "^2.31" -> "2.31", ">=1.0" -> "1.0"), so the version field is
// consistent across ecosystems.
func trimVerPrefix(v string) string {
	return strings.TrimLeft(v, "^~=><, ")
}

// stripInlineComment removes a trailing ` # comment` from a value.
func stripInlineComment(s string) string {
	if i := strings.Index(s, " #"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}
