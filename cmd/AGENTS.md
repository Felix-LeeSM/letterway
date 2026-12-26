---
type: Agent Guide
title: cmd Guide
description: Executable entrypoints for the heyagent server binary and the OKF/reference document linter.
tags: [agent-guide, go]
---

# `cmd/` Guide

`cmd/` holds the repository's `main` packages (layer `L3` composition roots in
`docs/architecture/backend-architecture.md#layers`).

- `cmd/heyagent` loads environment configuration, reads the wall clock
  (`time.Now`), handles OS signals, wires `internal/auth/store`,
  `internal/budget/store`, `internal/letters/store`, `internal/world/store`,
  `internal/photos/objectstore`, `internal/genai/gemini`, and `internal/httpapi`,
  and provides the `migrate`, `bootstrap`, `catalog`, and `--check-runtime`
  subcommands.
- `cmd/doclint` validates OKF v0.3 frontmatter, index bullets, document size
  limits, and `path#anchor` references across tracked files via
  `scripts/ci/docs.sh`.
- Keep domain rules, SQL queries, and HTTP serialization out of `cmd/`.
  Validate inputs and decide transitions inside `internal/` packages.
- Only `cmd/` reads the ambient wall clock (`time.Now`); pass clock functions or
  timestamps down into `internal/`.
