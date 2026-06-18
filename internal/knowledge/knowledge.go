// Package knowledge holds dep-regret's curated, embedded map of commonly
// regretted packages to their standard-library or native replacements.
//
// The data lives in data/replacements.json and is compiled into the binary, so
// dep-regret gives a useful verdict with zero network access. A live registry
// lookup, when available, refines the size numbers — but the *judgment* ("a
// built-in does this") comes from here.
package knowledge

import (
	_ "embed"
	"encoding/json"
	"sort"

	"github.com/agenticraptor/dep-regret/internal/ecosystem"
)

// Category classifies why a package tends to be regretted.
type Category string

// The categories, roughly in descending order of "you almost certainly don't
// need this".
const (
	// CategoryMicro marks a trivially small package doing something you can
	// write in a line or two.
	CategoryMicro Category = "micro"
	// CategoryHasStdlib marks packages that a standard-library or built-in
	// language feature can replace.
	CategoryHasStdlib Category = "has_stdlib"
	// CategoryDeprecated marks packages that are unmaintained or superseded and
	// should be migrated away from regardless of size.
	CategoryDeprecated Category = "deprecated"
	// CategoryHeavyweight marks large packages often pulled in for a fraction of
	// their surface — sometimes genuinely justified, so we judge them gently.
	CategoryHeavyweight Category = "heavyweight"
)

// Label returns a short human-readable label for a category.
func (c Category) Label() string {
	switch c {
	case CategoryMicro:
		return "micro-package"
	case CategoryHasStdlib:
		return "standard-library equivalent"
	case CategoryDeprecated:
		return "deprecated / unmaintained"
	case CategoryHeavyweight:
		return "heavyweight"
	}
	return string(c)
}

// Entry is a single curated record.
type Entry struct {
	Name         string              `json:"name"`
	Ecosystem    ecosystem.Ecosystem `json:"ecosystem"`
	Category     Category            `json:"category"`
	Replacement  string              `json:"replacement"`
	Since        string              `json:"since,omitempty"`
	DIYLines     int                 `json:"diy_lines"`
	ApproxSizeMB float64             `json:"approx_size_mb,omitempty"`
	Note         string              `json:"note"`
}

//go:embed data/replacements.json
var rawData []byte

type dataFile struct {
	Entries []Entry `json:"entries"`
}

var (
	byKey   = map[string]Entry{}
	ordered []Entry
)

func init() {
	var df dataFile
	if err := json.Unmarshal(rawData, &df); err != nil {
		// The data file is embedded and tested; a parse failure is a build-time
		// programming error, so failing loudly is correct.
		panic("knowledge: invalid embedded replacements.json: " + err.Error())
	}
	for _, e := range df.Entries {
		byKey[key(e.Ecosystem, e.Name)] = e
		ordered = append(ordered, e)
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Ecosystem != ordered[j].Ecosystem {
			return ordered[i].Ecosystem < ordered[j].Ecosystem
		}
		return ordered[i].Name < ordered[j].Name
	})
}

func key(e ecosystem.Ecosystem, name string) string {
	return string(e) + "|" + ecosystem.NormalizeName(e, name)
}

// Lookup returns the curated entry for a package, if one exists.
func Lookup(e ecosystem.Ecosystem, name string) (Entry, bool) {
	entry, ok := byKey[key(e, name)]
	return entry, ok
}

// All returns every entry, in a stable order.
func All() []Entry {
	out := make([]Entry, len(ordered))
	copy(out, ordered)
	return out
}

// Count returns the total number of curated entries.
func Count() int { return len(ordered) }

// CountFor returns the number of entries for a single ecosystem.
func CountFor(e ecosystem.Ecosystem) int {
	n := 0
	for _, entry := range ordered {
		if entry.Ecosystem == e {
			n++
		}
	}
	return n
}
