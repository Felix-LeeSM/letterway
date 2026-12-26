---
type: Agent Guide
title: .github Guide
description: GitHub Actions boundaries, production Environment secrets, branch policy, and the mandatory PR review gate for heyagent.
tags: [agent-guide, github, ci]
---

# `.github/` Guide

GitHub Actions should call `scripts/ci/*` instead of duplicating check logic.
CI is the required project gate; do not depend on local git hooks.

M1 workflows (`docs/plans/heyagent.md#milestones`):

- PR and main checks (`.github/workflows/ci.yml`, in place): `scripts/ci/all.sh`, which
  runs shellcheck, golangci-lint and `go test ./...`, and web `pnpm check`,
  `pnpm lint` (Biome), `pnpm test`, `pnpm build`. `scripts/ci/all.sh` finishes with `scripts/ci/release.sh`.
  CI then runs `scripts/image.sh "$GITHUB_SHA"` without publishing. Tool versions come from
  `.mise.toml` through `jdx/mise-action`. Document checks run through `scripts/ci/docs.sh`.
- `.github/workflows/release.yml` uses `workflow_dispatch` on `main` only.
  `scripts/check-release.sh` checks a `vX.Y.Z` tag and live `main` against
  `GITHUB_SHA` before publishing.
  `scripts/publish.sh` pushes `haradwaith/heyagent:<tag>` for `linux/arm64`.
  Keep repository variable `M1_RELEASE_ENABLED` unset until the conditions in
  `docs/plans/heyagent/ci-cd.md#permissions` hold.
- Keep runtime and deployment credentials in private operations. The public
  `production` Environment contains only `DOCKERHUB_TOKEN`.
- Treat `DOCKERHUB_TOKEN` as a credential that may grant access to multiple
  repositories. Check its scope and read it only in the image publish job.
- Never enable shell tracing around secrets. Do not add `pull_request_target`
  triggers.
- `.github/assets/` holds static theme-aware SVG banners and synthetic `@2x`
  UI preview screenshots referenced by `README.md`; never commit real user data
  or secrets there.

Repository policy:

- Work on topic branches and merge to `main` through PRs; keep squash merge as
  the default.
- Require both GitHub Actions contexts `Checks` and `Review gate` on
  `main` for everyone including admins. Never use a bypass or push directly.
- `.github/workflows/review-gate.yml` runs `scripts/ci/review_gate.py`
  from the default branch. Follow `docs/architecture/agent-workflow.md#review-gate`
  for the exact independent review, SHA and label sequence.
