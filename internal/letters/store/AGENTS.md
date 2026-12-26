---
type: Agent Guide
title: Reply Store Guide
description: Assemble owner-scoped reply inputs, persist threads/notes/notifications, and fence every worker write by lease_generation.
tags: [agent-guide, go]
---

# Reply Store Guide

`internal/letters/store` is the `L1` PostgreSQL store and worker for private
correspondence (`docs/architecture/backend-architecture.md#layers`).

- Own SQL queries for `threads`, `letters`, `letter_photos`, `letter_notes`,
  `saved_notes`, `notifications`, `user_favourites`, `reply_jobs`,
  `reply_job_inputs`, and `relationship_*`.
- Fence every worker update with `status = 'generating'`, `lease_generation`,
  and `lease_until > clock_timestamp()`.
- Reuse `internal/letters` rules (`MaxBatchRunes`, `MaxBatchPhotos`, `Split`,
  `JobProgress`, `DecideFailure`, `AdminJobTransition`) and
  `internal/memory.Visible`.
- Keep read-only `GetThread` lock-free using a `REPEATABLE READ` read-only
  transaction. Do not import `net/http` or `internal/httpapi` in production
  files.
- Run `go test -race ./internal/letters/store/...` for package changes.
