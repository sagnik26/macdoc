# Contributing to macdoc

Thanks for helping. macdoc deletes files on people's Macs, so the rules below
are strict on purpose. Read `docs/safety/safety-model.md` and the decision records in `docs/decisions/`
before changing anything that removes, moves or runs commands. `docs/README.md` indexes every
doc, and `docs/architecture/` shows how the parts fit together.

## Ground rules

- Only `internal/executor` may delete, move or run mutating commands. The
  `make forbidcheck` and `make importcheck` checks enforce this.
- Every cleanup comes from a recipe in `internal/recipes/catalog/*.yaml`.
- Removal always needs a person at a real terminal. The one exception is
  `macdoc reclaim --tier safe|caution --yes` (ADR 0014); don't add any other
  non-interactive bypass.
- Output tone is neutral: say what is known, show what restoring costs, and
  never use scare language (`docs/product/cli-ux.md` §2).

## Before you open a pull request

```bash
make check      # test (race on), lint, importcheck, forbidcheck, threatcheck
make cover      # coverage across packages
```

- Tests live in `internal/<pkg>/tests/` as `package tests`, and use only
  exported names. Keep it that way.
- Update the docs in the same change when behaviour or design changes.
- Use small, focused commits with messages that explain why.

## Adding a recipe

Each recipe needs three tests (see `docs/safety/recipe-catalog.md` §3):

1. a **positive** test: the recipe finds the real target;
2. a **look-alike negative** test: a similar but different folder is not touched;
3. a **precondition-failure** test: the recipe refuses when a precondition fails.

A recipe must name its target by an identifier the tool itself lists. It must
not use a shell or a path typed by the user. `sudo` is allowed only for the
`system` method's fixed commands (ADR 0014), run by
`internal/executor/privileged.go`.

## Reporting security problems

Please don't open a public issue for a security problem. See `SECURITY.md`.
