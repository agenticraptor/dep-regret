# The knowledge base

The "a built-in already does this" judgments that make `dep-regret` feel smart
come from a curated, human-reviewed dataset — not from an LLM guessing at scan
time. The data lives in
[`internal/knowledge/data/replacements.json`](../internal/knowledge/data/replacements.json)
and is embedded into the binary at build time, so it works with zero network
access.

## Why a curated dataset (and not an LLM)?

- **Reliability.** "Does the standard library do X since version Y?" has a
  correct answer. A static, reviewed dataset gives the same correct answer every
  time, offline, in milliseconds.
- **Trust.** Every entry is human-readable and reviewable in a pull request.
- **Speed & privacy.** No tokens, no latency, no data leaving your machine.

The LLM in `dep-regret` is reserved for the *creative* task it's actually good
at: drafting the replacement code when you run `inline --apply`.

## Schema

```json
{
  "name": "pytz",
  "ecosystem": "pypi",
  "category": "has_stdlib",
  "replacement": "zoneinfo (standard library)",
  "since": "Python 3.9",
  "diy_lines": 2,
  "approx_size_mb": 0.5,
  "note": "The standard library ships an IANA time-zone database via zoneinfo since 3.9."
}
```

| Field | Meaning |
|-------|---------|
| `name` | Canonical package name (full module path for Go). |
| `ecosystem` | `npm` · `pypi` · `cargo` · `go`. |
| `category` | `micro` · `has_stdlib` · `deprecated` · `heavyweight` (see below). |
| `replacement` | What to use instead. |
| `since` | When the native/stdlib option became available (optional). |
| `diy_lines` | Rough number of lines to do it yourself. |
| `approx_size_mb` | Offline size estimate; a live lookup overrides it. |
| `note` | A fair, accurate, one-sentence explanation. |

## Categories

- **`micro`** — a trivially small package doing something you can write in a line
  or two (`is-odd`, `classnames`).
- **`has_stdlib`** — a standard-library or built-in language feature does the job
  (`left-pad` → `padStart`, `pytz` → `zoneinfo`). The strongest "inline it" case.
- **`deprecated`** — unmaintained or superseded; migrate regardless of size
  (`request`, `github.com/dgrijalva/jwt-go`).
- **`heavyweight`** — large and often pulled in for a fraction of its surface,
  but sometimes genuinely justified (`moment`, `lodash`, `requests`). Scored
  gently on purpose.

## Coverage

Run `dep-regret doctor` to see the current per-ecosystem entry counts. The set is
intentionally curated for *commonly-regretted* packages rather than exhaustive —
the goal is high-signal verdicts, not a registry mirror.

## Contributing entries

This is the single most valuable way to help. See the
[contributing guide](../CONTRIBUTING.md#adding-to-the-knowledge-base), or open a
[knowledge-base issue](https://github.com/agenticraptor/dep-regret/issues/new/choose).
The golden rule: **be fair and be accurate.** If a package is sometimes the right
call, say so in the note.
