# The regret score

`dep-regret` assigns every dependency a **regret score** from 0 to 100. The
score is **deterministic**: the same inputs always produce the same number. There
is no model and no randomness in the scoring path, which is what makes the
headline ("you could save ~6.5 MB") reproducible and trustworthy.

## Inputs

For each dependency, dep-regret gathers:

1. **A knowledge-base verdict** (optional) — whether the package appears in the
   curated [knowledge base](knowledge-base.md), and if so, its category.
2. **Install size** — the unpacked/published size, fetched live from the registry
   when online, or the curated estimate when offline.
3. **Direct dependency count** — fetched live where the registry exposes it.
4. **Registry deprecation** — whether the registry itself flags the package as
   deprecated.

## The formula

The score starts at 0 and adds the following, then caps at 100:

| Signal | Contribution |
|--------|-------------:|
| Category `micro` (a few lines replaces it) | +60 |
| Category `has_stdlib` (a built-in does it) | +55 |
| Category `deprecated` (unmaintained/superseded) | +45 |
| Category `heavyweight` (large, partial use) | +25 |
| Registry-reported deprecation (if not already a deprecated KB entry) | +40 |
| Install size | `+3 × size_MB`, capped at +30 |
| Direct dependency count | `+1 × count`, capped at +15 |

### Why these numbers?

- **Category dominates.** Whether a *standard-library equivalent exists* is the
  strongest signal that you don't need a package, so categories carry the most
  weight. Size and dependency count are secondary — a small package you still
  don't need is more regrettable than a large one you do.
- **Size and deps are capped** so a single 50 MB package can't drown out the
  category signal, and so the score stays bounded and comparable across projects.
- **Heavyweight is deliberately gentle (+25).** Libraries like `axios`,
  `requests`, and `testify` are widely loved and often justified. dep-regret
  nudges you to *look*, it doesn't shame you for keeping them.

## Verdict bands

| Score | Verdict | Meaning |
|------:|---------|---------|
| 0–24 | **KEEP** | Looks reasonable. |
| 25–44 | **REVIEW** | Worth a look. |
| 45–69 | **RECONSIDER** | You probably have a lighter option. |
| 70–100 | **REGRET** | You almost certainly don't need this. |

## Savings math

The scan summary ("save ~X MB and Y dependencies by inlining N of M") sums the
size and direct-dependency counts of every dependency whose verdict is **not
KEEP**. It is an upper-bound estimate of what you could remove — not a promise
that every flagged package can be dropped without thought.

## Worked example

`left-pad` on npm, scanned online:

- Knowledge base: `has_stdlib` (→ `String.prototype.padStart()`) → **+55**
- Registry flags it deprecated → **+40**
- Size ~10 KB → +0 (rounds to 0)
- 0 direct dependencies → +0

Total: **95 → REGRET.** And the suggested fix is one built-in method call.
