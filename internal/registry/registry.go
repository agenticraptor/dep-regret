// Package registry performs best-effort, read-only lookups of a package's real
// install size and dependency count from public registries (npm, PyPI,
// crates.io, the Go module proxy).
//
// Every lookup is best-effort: if the network is unavailable, the registry is
// slow, or the response is unexpected, Fetch returns an Info with OK=false and
// the caller falls back to the embedded knowledge base. dep-regret never
// requires the network to produce a verdict.
package registry

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/agenticraptor/dep-regret/internal/ecosystem"
)

// Info is the normalized result of a registry lookup.
type Info struct {
	Name       string              // package name as queried
	Ecosystem  ecosystem.Ecosystem // ecosystem queried
	Version    string              // resolved version, if known
	SizeMB     float64             // install/unpacked size in MB, 0 if unknown
	DirectDeps int                 // number of direct dependencies, -1 if unknown
	Deprecated bool                // registry-reported deprecation
	Source     string              // where the data came from ("npm", "offline", ...)
	OK         bool                // true if real data was retrieved
}

// userAgent identifies dep-regret politely to registries (crates.io requires
// a UA and several registries appreciate one).
const userAgent = "dep-regret (+https://github.com/agenticraptor/dep-regret)"

// Client fetches registry metadata.
type Client struct {
	HTTP    *http.Client
	Offline bool
}

// New returns a Client. When offline is true, Fetch always reports OK=false
// without touching the network.
func New(offline bool) *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 6 * time.Second},
		Offline: offline,
	}
}

// Fetch looks up a single dependency. It never returns an error: failure is
// expressed as Info{OK: false}.
func (c *Client) Fetch(ctx context.Context, dep ecosystem.Dependency) Info {
	base := Info{Name: dep.Name, Ecosystem: dep.Ecosystem, DirectDeps: -1, Source: "offline"}
	if c == nil || c.Offline {
		return base
	}
	switch dep.Ecosystem {
	case ecosystem.NPM:
		return c.fetchNPM(ctx, dep, base)
	case ecosystem.PyPI:
		return c.fetchPyPI(ctx, dep, base)
	case ecosystem.Cargo:
		return c.fetchCargo(ctx, dep, base)
	case ecosystem.Go:
		return c.fetchGo(ctx, dep, base)
	}
	return base
}

func (c *Client) get(ctx context.Context, url string) ([]byte, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20)) // cap at 8MB
	if err != nil {
		return nil, false
	}
	return body, true
}

// --- npm ---

func (c *Client) fetchNPM(ctx context.Context, dep ecosystem.Dependency, base Info) Info {
	body, ok := c.get(ctx, "https://registry.npmjs.org/"+url.PathEscape(dep.Name)+"/latest")
	if !ok {
		return base
	}
	info, ok := parseNPMManifest(body)
	if !ok {
		return base
	}
	info.Name, info.Ecosystem, info.Source, info.OK = dep.Name, ecosystem.NPM, "npm", true
	return info
}

func parseNPMManifest(body []byte) (Info, bool) {
	var m struct {
		Version      string            `json:"version"`
		Deprecated   json.RawMessage   `json:"deprecated"`
		Dependencies map[string]string `json:"dependencies"`
		Dist         struct {
			UnpackedSize int64 `json:"unpackedSize"`
		} `json:"dist"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		return Info{}, false
	}
	return Info{
		Version:    m.Version,
		SizeMB:     bytesToMB(m.Dist.UnpackedSize),
		DirectDeps: len(m.Dependencies),
		Deprecated: len(m.Deprecated) > 0 && string(m.Deprecated) != "null" && string(m.Deprecated) != "false",
	}, true
}

// --- PyPI ---

func (c *Client) fetchPyPI(ctx context.Context, dep ecosystem.Dependency, base Info) Info {
	body, ok := c.get(ctx, "https://pypi.org/pypi/"+url.PathEscape(dep.Name)+"/json")
	if !ok {
		return base
	}
	info, ok := parsePyPIJSON(body)
	if !ok {
		return base
	}
	info.Name, info.Ecosystem, info.Source, info.OK = dep.Name, ecosystem.PyPI, "pypi", true
	return info
}

func parsePyPIJSON(body []byte) (Info, bool) {
	var m struct {
		Info struct {
			Version      string   `json:"version"`
			RequiresDist []string `json:"requires_dist"`
			Yanked       bool     `json:"yanked"`
		} `json:"info"`
		URLs []struct {
			PackageType string `json:"packagetype"`
			Size        int64  `json:"size"`
		} `json:"urls"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		return Info{}, false
	}
	var wheel, sdist int64
	for _, u := range m.URLs {
		switch u.PackageType {
		case "bdist_wheel":
			if u.Size > wheel {
				wheel = u.Size
			}
		case "sdist":
			if u.Size > sdist {
				sdist = u.Size
			}
		}
	}
	size := wheel
	if size == 0 {
		size = sdist
	}
	return Info{
		Version:    m.Info.Version,
		SizeMB:     bytesToMB(size),
		DirectDeps: countRuntimeRequires(m.Info.RequiresDist),
		Deprecated: m.Info.Yanked,
	}, true
}

// countRuntimeRequires counts requires_dist entries that apply to a normal
// install (i.e. excludes optional/extra dependencies gated behind an extra).
func countRuntimeRequires(reqs []string) int {
	n := 0
	for _, r := range reqs {
		if strings.Contains(r, "extra ==") {
			continue
		}
		n++
	}
	return n
}

// --- crates.io ---

func (c *Client) fetchCargo(ctx context.Context, dep ecosystem.Dependency, base Info) Info {
	body, ok := c.get(ctx, "https://crates.io/api/v1/crates/"+url.PathEscape(dep.Name))
	if !ok {
		return base
	}
	info, ok := parseCratesJSON(body)
	if !ok {
		return base
	}
	info.Name, info.Ecosystem, info.Source, info.OK = dep.Name, ecosystem.Cargo, "crates.io", true
	return info
}

func parseCratesJSON(body []byte) (Info, bool) {
	var m struct {
		Crate struct {
			MaxStableVersion string `json:"max_stable_version"`
			MaxVersion       string `json:"max_version"`
		} `json:"crate"`
		Versions []struct {
			Num       string `json:"num"`
			CrateSize int64  `json:"crate_size"`
			Yanked    bool   `json:"yanked"`
		} `json:"versions"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		return Info{}, false
	}
	want := m.Crate.MaxStableVersion
	if want == "" {
		want = m.Crate.MaxVersion
	}
	var size int64
	version := want
	for _, v := range m.Versions {
		if v.Num == want {
			size = v.CrateSize
			break
		}
	}
	if size == 0 && len(m.Versions) > 0 {
		size = m.Versions[0].CrateSize
		version = m.Versions[0].Num
	}
	return Info{
		Version:    version,
		SizeMB:     bytesToMB(size),
		DirectDeps: -1, // would require a second request; left unknown
	}, true
}

// --- Go module proxy ---

func (c *Client) fetchGo(ctx context.Context, dep ecosystem.Dependency, base Info) Info {
	mod := goModuleEscape(dep.Name)
	verBody, ok := c.get(ctx, "https://proxy.golang.org/"+mod+"/@latest")
	if !ok {
		return base
	}
	var v struct {
		Version string `json:"Version"`
	}
	if err := json.Unmarshal(verBody, &v); err != nil || v.Version == "" {
		return base
	}
	size, ok := c.headSize(ctx, "https://proxy.golang.org/"+mod+"/@v/"+v.Version+".zip")
	info := base
	info.Version = strings.TrimPrefix(v.Version, "v")
	info.Source, info.OK = "go-proxy", true
	if ok {
		info.SizeMB = bytesToMB(size)
	}
	return info
}

func (c *Client) headSize(ctx context.Context, url string) (int64, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, false
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, false
	}
	n, _ := io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<20))
	return n, n > 0
}

// goModuleEscape applies the Go module proxy's case-encoding: an uppercase
// letter X becomes "!x".
func goModuleEscape(mod string) string {
	var b strings.Builder
	for _, r := range mod {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('!')
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func bytesToMB(b int64) float64 {
	if b <= 0 {
		return 0
	}
	return float64(b) / (1000 * 1000)
}
