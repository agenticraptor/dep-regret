package cli

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/agenticraptor/dep-regret/internal/analyze"
	"github.com/agenticraptor/dep-regret/internal/ecosystem"
	"github.com/agenticraptor/dep-regret/internal/registry"
	"github.com/agenticraptor/dep-regret/internal/render"
)

const (
	guardMarkerStart = "# >>> dep-regret guard >>>"
	guardMarkerEnd   = "# <<< dep-regret guard <<<"
	// guardDeclineExit is the exit code guard-check returns when the user
	// explicitly declines. The shell hooks abort the install ONLY on this code,
	// so a missing binary or an unexpected crash never blocks an install.
	guardDeclineExit = 10
)

func runGuard(args []string) int {
	fs := flag.NewFlagSet("guard", flag.ContinueOnError)
	var install, uninstall, print bool
	var shell string
	fs.BoolVar(&print, "print", false, "print the shell hook snippet to stdout (default)")
	fs.BoolVar(&install, "install", false, "add the hook to your shell rc file")
	fs.BoolVar(&uninstall, "uninstall", false, "remove the hook from your shell rc file")
	fs.StringVar(&shell, "shell", "", "shell to target: bash | zsh (auto-detected from $SHELL)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: dep-regret guard [--print | --install | --uninstall] [--shell bash|zsh]\n\nInstall shell hooks (bash/zsh) so that 'npm install', 'pip install', 'cargo add'\nand 'go get' run a dep-regret check — and ask for confirmation — before adding a\nflagged package. The hooks fail open: if dep-regret is missing or errors, your\ninstall still runs.\n\nFlags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}

	switch {
	case install:
		return guardInstall(shell)
	case uninstall:
		return guardUninstall(shell)
	default:
		fmt.Print(guardSnippet())
		fmt.Fprintln(os.Stderr, "\n# Add the snippet above to your shell rc, or run: dep-regret guard --install")
		return 0
	}
}

// guardSnippet returns POSIX-shell functions (bash/zsh compatible) that wrap the
// package managers. The wrappers are deliberately fail-open: they only abort an
// install when dep-regret exits with guardDeclineExit (an explicit user "no").
func guardSnippet() string {
	return guardMarkerStart + `
# Added by ` + "`dep-regret guard --install`" + `. Remove with ` + "`dep-regret guard --uninstall`" + `.
#
# These wrappers FAIL OPEN: if dep-regret is not installed or errors for any
# reason, your package manager runs exactly as normal. An install is only
# stopped when you explicitly answer "no" at the dep-regret prompt.
_dep_regret_guard() {
  command -v dep-regret >/dev/null 2>&1 || return 0   # not installed -> don't interfere
  command dep-regret guard-check "$@"
  [ "$?" -eq 10 ] && return 10                          # 10 = you declined
  return 0                                              # any other outcome -> allow
}

npm() {
  case "$1" in
    install|i|in|ins|inst|add) _dep_regret_guard npm "${@:2}" || return 1 ;;
  esac
  command npm "$@"
}
pnpm() {
  case "$1" in
    add|install|i) _dep_regret_guard npm "${@:2}" || return 1 ;;
  esac
  command pnpm "$@"
}
yarn() {
  case "$1" in
    add) _dep_regret_guard npm "${@:2}" || return 1 ;;
  esac
  command yarn "$@"
}
pip() {
  case "$1" in
    install) _dep_regret_guard pypi "${@:2}" || return 1 ;;
  esac
  command pip "$@"
}
pip3() {
  case "$1" in
    install) _dep_regret_guard pypi "${@:2}" || return 1 ;;
  esac
  command pip3 "$@"
}
cargo() {
  case "$1" in
    add) _dep_regret_guard cargo "${@:2}" || return 1 ;;
  esac
  command cargo "$@"
}
go() {
  case "$1" in
    get) _dep_regret_guard go "${@:2}" || return 1 ;;
  esac
  command go "$@"
}
` + guardMarkerEnd + "\n"
}

func guardRCPath(shell string) (string, error) {
	if shell == "" {
		shell = filepath.Base(os.Getenv("SHELL"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch shell {
	case "zsh":
		return filepath.Join(home, ".zshrc"), nil
	case "bash", "":
		return filepath.Join(home, ".bashrc"), nil
	default:
		return "", fmt.Errorf("unsupported shell %q (guard supports bash and zsh; use --shell, or add the snippet from `dep-regret guard --print` manually)", shell)
	}
}

func guardInstall(shell string) int {
	rc, err := guardRCPath(shell)
	if err != nil {
		return fail("%v", err)
	}
	existing, _ := os.ReadFile(rc)
	backup := backupFile(rc, existing)

	cleaned := removeGuardBlock(string(existing))
	if cleaned != "" && !strings.HasSuffix(cleaned, "\n") {
		cleaned += "\n"
	}
	updated := cleaned + "\n" + guardSnippet()
	if err := writeFileAtomic(rc, []byte(updated), 0o644); err != nil {
		return fail("writing %s: %v", rc, err)
	}
	fmt.Printf("Installed dep-regret guard into %s\n", rc)
	if backup != "" {
		fmt.Printf("A backup of your previous file is at %s\n", backup)
	}
	fmt.Printf("Restart your shell or run: source %s\n", rc)
	return 0
}

func guardUninstall(shell string) int {
	rc, err := guardRCPath(shell)
	if err != nil {
		return fail("%v", err)
	}
	existing, err := os.ReadFile(rc)
	if err != nil {
		return fail("reading %s: %v", rc, err)
	}
	if !strings.Contains(string(existing), guardMarkerStart) {
		fmt.Printf("No dep-regret guard found in %s — nothing to do.\n", rc)
		return 0
	}
	backup := backupFile(rc, existing)
	updated := removeGuardBlock(string(existing))
	if err := writeFileAtomic(rc, []byte(updated), 0o644); err != nil {
		return fail("writing %s: %v", rc, err)
	}
	fmt.Printf("Removed dep-regret guard from %s\n", rc)
	if backup != "" {
		fmt.Printf("A backup of your previous file is at %s\n", backup)
	}
	return 0
}

// backupFile writes a .dep-regret.bak copy of an existing file's contents and
// returns the backup path (empty if there was nothing to back up).
func backupFile(path string, data []byte) string {
	if len(data) == 0 {
		return ""
	}
	bak := path + ".dep-regret.bak"
	if err := os.WriteFile(bak, data, 0o644); err != nil {
		return ""
	}
	return bak
}

// writeFileAtomic writes data to a temp file in the same directory and renames
// it into place, so an interrupted write can never leave a half-written rc file.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".dep-regret-rc-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

// removeGuardBlock strips a previously-installed guard block (inclusive of its
// markers and the blank line before it).
func removeGuardBlock(s string) string {
	start := strings.Index(s, guardMarkerStart)
	if start < 0 {
		return s
	}
	end := strings.Index(s, guardMarkerEnd)
	if end < 0 {
		return s[:start]
	}
	end += len(guardMarkerEnd)
	// Swallow a trailing newline after the end marker.
	if end < len(s) && s[end] == '\n' {
		end++
	}
	// Swallow a single blank line immediately before the block.
	before := strings.TrimRight(s[:start], " \t")
	before = strings.TrimSuffix(before, "\n")
	return before + s[end:]
}

// runGuardCheck is invoked by the installed shell hooks. It analyzes the named
// packages and, if any are flagged, asks the user whether to proceed. It returns
// guardDeclineExit ONLY when the user explicitly declines at an interactive
// prompt; in every other case (no packages, errors, non-interactive shells) it
// returns 0 so the install is never blocked unexpectedly.
func runGuardCheck(args []string) int {
	if len(args) == 0 {
		return 0
	}
	e, _, err := resolveEcosystem(args[0], ".")
	if err != nil {
		return 0 // never block because of our own confusion
	}
	var deps []ecosystem.Dependency
	for _, tok := range args[1:] {
		if strings.HasPrefix(tok, "-") {
			continue
		}
		name, version := splitNameVersion(tok)
		if name == "" {
			continue
		}
		deps = append(deps, ecosystem.Dependency{Name: name, Version: version, Ecosystem: e})
	}
	if len(deps) == 0 {
		return 0
	}

	client := registry.New(false)
	infos := fetchAll(client, deps)

	color := os.Getenv("NO_COLOR") == "" && render.IsTerminal(os.Stderr)
	var flagged []analyze.Finding
	for i, d := range deps {
		f := analyze.Analyze(d, infos[i])
		if f.Verdict != analyze.VerdictKeep {
			flagged = append(flagged, f)
		}
	}
	if len(flagged) == 0 {
		return 0 // nothing to regret — let the install proceed silently
	}

	fmt.Fprintln(os.Stderr)
	for _, f := range flagged {
		_ = render.Finding(os.Stderr, f, render.Options{Format: render.FormatTerm, Color: color})
	}
	noun := "this dependency"
	if len(flagged) > 1 {
		noun = "these dependencies"
	}
	if confirm(fmt.Sprintf("\nAdd %s anyway? [y/N] ", noun)) {
		return 0
	}
	fmt.Fprintln(os.Stderr, "Aborted by dep-regret. Tip: `dep-regret inline <pkg>` for a removal prompt.")
	return guardDeclineExit
}

// confirm reads a yes/no answer. It prefers the controlling terminal so the
// prompt works even when the calling command's stdin is a pipe. In a
// non-interactive context (no TTY at all) it returns true — dep-regret must
// never block a scripted or CI install.
func confirm(prompt string) bool {
	if tty, err := os.Open("/dev/tty"); err == nil {
		defer tty.Close()
		fmt.Fprint(os.Stderr, prompt)
		return readAffirmative(tty)
	}
	if render.IsTerminal(os.Stdin) {
		fmt.Fprint(os.Stderr, prompt)
		return readAffirmative(os.Stdin)
	}
	fmt.Fprintln(os.Stderr, "(dep-regret guard: non-interactive shell — allowing the install without prompting)")
	return true
}

// readAffirmative returns true for an explicit yes. End-of-input returns true
// (fail open) so we never hang or block when no answer can be read.
func readAffirmative(r io.Reader) bool {
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		return true
	}
	ans := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return ans == "y" || ans == "yes"
}
