package render

import (
	"strings"

	"github.com/agenticraptor/dep-regret/internal/analyze"
)

// palette applies ANSI styling, but only when enabled.
type palette struct{ on bool }

func newPalette(on bool) palette { return palette{on: on} }

func (p palette) wrap(code, s string) string {
	if !p.on || code == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (p palette) bold(s string) string { return p.wrap("1", s) }
func (p palette) dim(s string) string  { return p.wrap("2", s) }

func (p palette) verdict(v analyze.Verdict, s string) string {
	return p.wrap(verdictColor(v), s)
}

func verdictColor(v analyze.Verdict) string {
	switch v {
	case analyze.VerdictKeep:
		return "32" // green
	case analyze.VerdictReview:
		return "33" // yellow
	case analyze.VerdictReconsider:
		return "38;5;208" // orange
	case analyze.VerdictRegret:
		return "1;91" // bold bright red
	}
	return ""
}

// pad right-pads a (plain, ANSI-free) string to width w.
func pad(s string, w int) string {
	if n := w - len([]rune(s)); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

// lpad left-pads a (plain, ANSI-free) string to width w.
func lpad(s string, w int) string {
	if n := w - len([]rune(s)); n > 0 {
		return strings.Repeat(" ", n) + s
	}
	return s
}

// padVisible right-pads a string that may contain ANSI escapes, measuring only
// the visible width.
func padVisible(s string, w int, _ palette) string {
	if n := w - visibleWidth(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

// visibleWidth counts runes outside of ANSI escape sequences (ESC[ ... m).
func visibleWidth(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		switch {
		case inEsc:
			if r == 'm' {
				inEsc = false
			}
		case r == '\x1b':
			inEsc = true
		default:
			n++
		}
	}
	return n
}

// truncatePlain shortens a plain string to max runes, adding an ellipsis.
func truncatePlain(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}

// mdEscape escapes characters that would break a Markdown table cell.
func mdEscape(s string) string {
	return strings.ReplaceAll(s, "|", "\\|")
}
