---
type: Agent Guide
title: scripts Guide
description: Repository check scripts under scripts/ci that CI and local runs share.
tags: [agent-guide, ci]
---

# `scripts/` Guide

`scripts/ci/*.sh` hold every required check. `.github/workflows/ci.yml` and the
local `mise run check` task both call `scripts/ci/all.sh`, which runs
`scripts/ci/shell.sh` (bash -n and shellcheck), `scripts/ci/docs.sh`
(`go run ./cmd/doclint`: OKF v0.3 metadata, indexes, `path#anchor`
references, and document size limits, defined in
`docs/architecture/agent-workflow.md#okf-format`),
`scripts/ci/test-isolation.sh` (no real Gemini, or OCI Object Storage
host in `*_test.go`, `*.test.ts`, `tests/`, or `testdata/`),
`scripts/ci/modal-dialog.sh` (modals only through
`web/src/lib/components/ui/ModalDialog.svelte`),
`scripts/ci/tailwind.sh` (Svelte files style only with Tailwind classes; inline
styles may only pass CSS custom properties; files listed in
`scripts/ci/tailwind-allowlist.txt` are not migrated yet and the list may only
shrink),
`scripts/ci/web-arch.sh` (five-layer frontend imports, `data-slot`, `ui/*` controls,
zero legacy CSS classes, and zero arbitrary px/hex utilities),
`scripts/ci/go.sh` (golangci-lint fmt and run with `.golangci.yml`, then
`go test -race ./...`), `scripts/ci/web.sh` (`web/` check, lint, test, build),
`scripts/ci/browser.sh` (Playwright layout and computed-style checks over `web/build`),
and `scripts/ci/release.sh` (actionlint, embedded web tests and tag checks).

`scripts/image.sh` builds the ARM64 image. `scripts/check-release.sh`,
and `scripts/publish.sh` implement `docs/plans/heyagent/ci-cd.md#permissions`.

- Run scripts from the repository root; they use repository-relative paths.
- Tools come from the repository-root `.mise.toml`; scripts do not install them.
- Add a new check as its own `scripts/ci/<name>.sh` and call it from
  `scripts/ci/all.sh` instead of adding steps to the workflow file.
