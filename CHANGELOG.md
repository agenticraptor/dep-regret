# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.1] - 2026-06-16

### Security

- **Guard hooks now fail open.** The `npm`/`pip`/`cargo`/`go` shell wrappers
  installed by `guard` previously aborted an install whenever `dep-regret`
  returned non-zero — so a missing binary, a crash, or a non-interactive shell
  (CI, scripts) could silently break every install. They now run the real
  command in all of those cases and only stop an install when you explicitly
  decline at an interactive prompt (signalled by a dedicated exit code).
- **Safe dotfile editing.** `guard --install`/`--uninstall` now write
  `~/.zshrc`/`~/.bashrc` atomically (temp file + rename) and save a `.bak`
  backup first, so an interrupted run can't corrupt your shell config.
- **Robust registry URLs.** Package names are now URL-escaped before being
  placed in registry request paths.

### Changed

- `check` prints a friendly "no known concerns" line for clean results.
- `scan` shows a brief heads-up before live registry lookups.
- README wording clarified: dependency counts are sourced for npm and PyPI;
  install size is sourced for all four ecosystems.

## [0.1.0] - 2026-06-15

### Added

- Initial release. 🎉
- `scan` — analyze a project's manifests and rank dependencies by a deterministic
  0–100 **regret score**, with a quotable savings headline.
- `check <pkg>[@version]` — analyze a single package before adding it.
- `inline <pkg>` — generate an agent-ready prompt to replace a dependency with
  native/vendored code; `--apply` drafts the replacement with a configured LLM
  (Anthropic, OpenAI, or local Ollama).
- `guard` — install/print shell hooks that check (and confirm) packages at
  `npm install` / `pip install` / `cargo add` / `go get` time.
- `doctor`, `version`, and `help` commands.
- Support for **npm, PyPI, Cargo, and Go** manifests (package.json,
  requirements.txt, pyproject.toml, Cargo.toml, go.mod).
- Best-effort live size & dependency lookups from npmjs.org, pypi.org,
  crates.io, and proxy.golang.org, with a fully offline fallback.
- A curated, embedded **knowledge base** of 70+ commonly-regretted packages
  mapped to their standard-library / native replacements.
- Output formats: styled terminal, Markdown, JSON, and plain text.
- **Zero third-party dependencies** — enforced in CI.

[Unreleased]: https://github.com/agenticraptor/dep-regret/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/agenticraptor/dep-regret/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/agenticraptor/dep-regret/releases/tag/v0.1.0
