# Contributing to dep-regret

Thanks for your interest in contributing! `dep-regret` is an anti-bloat tool, so
it holds itself to its own standard: **zero third-party dependencies**, a small
focused surface, and a fast static binary. Contributions that keep it that way
are especially appreciated.

## Getting started

```bash
git clone https://github.com/agenticraptor/dep-regret
cd dep-regret
make build         # build into ./bin/dep-regret
make test          # run the unit tests
./bin/dep-regret scan testdata/sample-npm    # try it
```

Requirements:

- Go 1.22 or newer
- (optional) [`golangci-lint`](https://golangci-lint.run/) for `make lint`
- (optional) [`goreleaser`](https://goreleaser.com/) for `make snapshot`

There is **no `go.sum`** and there should never be one. If `go mod tidy` creates
a `go.sum` or adds a `require` block, a dependency crept in — back it out. CI
enforces this with a dedicated `zero-deps` job.

## Adding to the knowledge base

This is the highest-leverage contribution you can make. The knowledge base lives
in [`internal/knowledge/data/replacements.json`](internal/knowledge/data/replacements.json).
Each entry is one JSON object:

```json
{
  "name": "left-pad",
  "ecosystem": "npm",
  "category": "has_stdlib",
  "replacement": "String.prototype.padStart()",
  "since": "ES2017",
  "diy_lines": 1,
  "approx_size_mb": 0.01,
  "note": "One built-in string method does exactly this."
}
```

Guidelines:

- **`ecosystem`** is one of `npm`, `pypi`, `cargo`, `go`. Use the canonical
  package name (full module path for Go, e.g. `github.com/pkg/errors`).
- **`category`** is one of:
  - `micro` — a few lines of your own code replaces it.
  - `has_stdlib` — a standard-library or native language feature does the job.
  - `deprecated` — unmaintained or superseded; migrate regardless of size.
  - `heavyweight` — large, often pulled in for a fraction of its surface.
- **Be fair.** If a package is genuinely useful and only *sometimes* avoidable
  (`requests`, `axios`, `testify`), mark it `heavyweight` and say so in the note.
  dep-regret flags things for a second look — it is not a witch hunt.
- **Be accurate.** Double-check the `since` version where a built-in replaced it.
- Add a test case in `internal/knowledge/knowledge_test.go` if you're adding a
  new category or an interesting edge case.

After editing, run `make test` — `TestAllEntriesValid` checks that every entry is
well-formed.

## Development workflow

1. Fork the repo and create a feature branch from `main`.
2. Make your change, with tests where it makes sense.
3. Run the full check suite locally:
   ```bash
   make fmt vet test
   ```
4. Open a pull request. Fill in the PR template and link any related issue.

CI runs `gofmt`, `go vet`, `golangci-lint`, the test suite on Linux/macOS/Windows,
and the zero-dependency check. All must pass before review.

## Commit messages

We use [Conventional Commits](https://www.conventionalcommits.org/). This keeps
the generated changelog readable and drives semantic-version bumps.

```
feat: add crates.io transitive-dependency counts
fix: handle scoped npm names in check
docs: clarify the regret-score table
feat(kb): add ansi_term -> anstyle entry
chore: bump actions/checkout to v4
```

## Coding guidelines

- **Zero dependencies, always.** Prefer the standard library. If you think you
  truly need a third-party package, open an issue first — the answer is almost
  certainly "we can do it with stdlib."
- **Tolerant parsing.** Anything reading external data (manifests, registry
  responses) must degrade gracefully — skip the bad record, never crash a scan.
- **The offline path is sacred.** The tool must stay useful with `--offline` and
  no network. If you touch analysis, make sure the embedded knowledge base still
  produces a sensible verdict.
- **Deterministic scoring.** The regret score must remain reproducible. Don't
  introduce nondeterminism into `internal/analyze`.
- **Format with `gofmt -s`** and keep `go vet` clean.

## Good first issues

- Add knowledge-base entries (see above).
- Add a new ecosystem: Ruby (`Gemfile`), Maven (`pom.xml`), or NuGet.
- Improve transitive-dependency resolution (true closure, not just direct).
- Add a `--json` schema doc and a `--ci` mode that exits non-zero on REGRET.

## Reporting bugs & requesting features

Use the [issue templates](https://github.com/agenticraptor/dep-regret/issues/new/choose).
For anything security-related, please follow [SECURITY.md](SECURITY.md) instead
of opening a public issue.

## License

By contributing, you agree that your contributions will be licensed under the
[MIT License](LICENSE).
