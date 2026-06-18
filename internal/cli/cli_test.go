package cli

import (
	"flag"
	"os"
	"testing"

	"github.com/agenticraptor/dep-regret/internal/ecosystem"
)

func TestSplitNameVersion(t *testing.T) {
	cases := []struct {
		in      string
		name    string
		version string
	}{
		{"left-pad", "left-pad", ""},
		{"left-pad@1.3.0", "left-pad", "1.3.0"},
		{"@scope/pkg", "@scope/pkg", ""},
		{"@scope/pkg@1.0.0", "@scope/pkg", "1.0.0"},
		{"", "", ""},
	}
	for _, c := range cases {
		name, version := splitNameVersion(c.in)
		if name != c.name || version != c.version {
			t.Errorf("splitNameVersion(%q) = (%q, %q), want (%q, %q)", c.in, name, version, c.name, c.version)
		}
	}
}

func TestResolveEcosystemExplicit(t *testing.T) {
	cases := map[string]ecosystem.Ecosystem{
		"npm":    ecosystem.NPM,
		"node":   ecosystem.NPM,
		"pip":    ecosystem.PyPI,
		"python": ecosystem.PyPI,
		"cargo":  ecosystem.Cargo,
		"rust":   ecosystem.Cargo,
		"go":     ecosystem.Go,
		"golang": ecosystem.Go,
	}
	for in, want := range cases {
		got, inferred, err := resolveEcosystem(in, ".")
		if err != nil {
			t.Errorf("%q: unexpected error %v", in, err)
		}
		if got != want {
			t.Errorf("%q: want %s, got %s", in, want, got)
		}
		if inferred {
			t.Errorf("%q: explicit choice should not be marked inferred", in)
		}
	}
}

func TestResolveEcosystemUnknown(t *testing.T) {
	if _, _, err := resolveEcosystem("haskell", "."); err == nil {
		t.Error("expected an error for an unknown ecosystem")
	}
}

func TestResolveEcosystemInferred(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, dir+"/Cargo.toml", "[dependencies]\nserde = \"1\"\n")
	got, inferred, err := resolveEcosystem("", dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != ecosystem.Cargo || !inferred {
		t.Errorf("want inferred Cargo, got %s inferred=%v", got, inferred)
	}
}

func TestParseArgsInterspersed(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	eco := fs.String("e", "", "")
	off := fs.Bool("offline", false, "")
	// Flag appears AFTER the positional — the standard parser would miss it.
	pos, err := parseArgs(fs, []string{"left-pad", "-e", "npm", "--offline"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pos) != 1 || pos[0] != "left-pad" {
		t.Errorf("positionals: got %v", pos)
	}
	if *eco != "npm" {
		t.Errorf("interspersed -e not parsed, got %q", *eco)
	}
	if !*off {
		t.Errorf("interspersed --offline not parsed")
	}
}

func TestExecuteVersionAndHelp(t *testing.T) {
	if code := Execute([]string{"version"}); code != 0 {
		t.Errorf("version exit code: %d", code)
	}
	if code := Execute([]string{"help"}); code != 0 {
		t.Errorf("help exit code: %d", code)
	}
}

func TestExecuteUnknownCommand(t *testing.T) {
	if code := Execute([]string{"frobnicate"}); code != 2 {
		t.Errorf("unknown command should exit 2, got %d", code)
	}
}

func TestExecuteScanOffline(t *testing.T) {
	code := Execute([]string{"scan", "../../testdata/sample-npm", "--offline", "--color", "never", "-f", "json"})
	if code != 0 {
		t.Errorf("scan exit code: %d", code)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
