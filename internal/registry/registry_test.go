package registry

import (
	"context"
	"math"
	"net/url"
	"testing"

	"github.com/agenticraptor/dep-regret/internal/ecosystem"
)

func approx(a, b float64) bool { return math.Abs(a-b) < 0.001 }

func TestParseNPMManifest(t *testing.T) {
	body := []byte(`{
		"version": "2.30.1",
		"dependencies": {"a": "1", "b": "2"},
		"dist": {"unpackedSize": 4400000}
	}`)
	info, ok := parseNPMManifest(body)
	if !ok {
		t.Fatal("expected ok")
	}
	if info.Version != "2.30.1" {
		t.Errorf("version: got %q", info.Version)
	}
	if !approx(info.SizeMB, 4.4) {
		t.Errorf("size: want 4.4, got %v", info.SizeMB)
	}
	if info.DirectDeps != 2 {
		t.Errorf("deps: want 2, got %d", info.DirectDeps)
	}
}

func TestParseNPMManifestDeprecated(t *testing.T) {
	body := []byte(`{"version":"2.0.0","deprecated":"this package is no longer maintained","dist":{"unpackedSize":1000}}`)
	info, ok := parseNPMManifest(body)
	if !ok || !info.Deprecated {
		t.Errorf("expected deprecated=true, got ok=%v deprecated=%v", ok, info.Deprecated)
	}
}

func TestParsePyPIJSON(t *testing.T) {
	body := []byte(`{
		"info": {"version": "1.0.0", "requires_dist": ["urllib3", "certifi", "pytest; extra == 'test'"], "yanked": false},
		"urls": [
			{"packagetype": "sdist", "size": 100000},
			{"packagetype": "bdist_wheel", "size": 300000}
		]
	}`)
	info, ok := parsePyPIJSON(body)
	if !ok {
		t.Fatal("expected ok")
	}
	if !approx(info.SizeMB, 0.3) {
		t.Errorf("size: want 0.3 (prefer wheel), got %v", info.SizeMB)
	}
	if info.DirectDeps != 2 {
		t.Errorf("deps: want 2 (extras excluded), got %d", info.DirectDeps)
	}
}

func TestParseCratesJSON(t *testing.T) {
	body := []byte(`{
		"crate": {"max_stable_version": "1.4.0"},
		"versions": [
			{"num": "1.4.0", "crate_size": 50000, "yanked": false},
			{"num": "1.3.0", "crate_size": 40000, "yanked": false}
		]
	}`)
	info, ok := parseCratesJSON(body)
	if !ok {
		t.Fatal("expected ok")
	}
	if info.Version != "1.4.0" {
		t.Errorf("version: want 1.4.0, got %q", info.Version)
	}
	if !approx(info.SizeMB, 0.05) {
		t.Errorf("size: want 0.05, got %v", info.SizeMB)
	}
}

func TestGoModuleEscape(t *testing.T) {
	if got := goModuleEscape("github.com/Sirupsen/logrus"); got != "github.com/!sirupsen/logrus" {
		t.Errorf("escape: got %q", got)
	}
	if got := goModuleEscape("github.com/pkg/errors"); got != "github.com/pkg/errors" {
		t.Errorf("lowercase should be unchanged, got %q", got)
	}
}

func TestScopedNameEscaping(t *testing.T) {
	// The npm registry expects a scoped name as "@scope%2Fpkg" (slash escaped,
	// @ preserved). Verify url.PathEscape — which we rely on — does exactly that.
	if got := url.PathEscape("@scope/pkg"); got != "@scope%2Fpkg" {
		t.Errorf("scoped escape: got %q, want @scope%%2Fpkg", got)
	}
}

func TestBytesToMB(t *testing.T) {
	if !approx(bytesToMB(1000000), 1.0) {
		t.Errorf("1e6 bytes should be 1 MB")
	}
	if bytesToMB(0) != 0 || bytesToMB(-5) != 0 {
		t.Errorf("non-positive bytes should be 0 MB")
	}
}

func TestOfflineClientNeverFetches(t *testing.T) {
	c := New(true)
	info := c.Fetch(context.Background(), ecosystem.Dependency{Name: "left-pad", Ecosystem: ecosystem.NPM})
	if info.OK {
		t.Error("offline client must report OK=false")
	}
	if info.DirectDeps != -1 {
		t.Errorf("offline deps should be unknown (-1), got %d", info.DirectDeps)
	}
}

func TestNilClientSafe(t *testing.T) {
	var c *Client
	info := c.Fetch(context.Background(), ecosystem.Dependency{Name: "x", Ecosystem: ecosystem.NPM})
	if info.OK {
		t.Error("nil client should be safe and report OK=false")
	}
}
