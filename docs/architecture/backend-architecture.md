---
type: Architecture
title: Backend Architecture
description: Four-layer unidirectional Go backend hierarchy, computation ownership, error-code and HTTP-status contracts, lock and lease fencing, world isolation, and automated enforcement.
tags: [architecture, go, backend, security, storage]
status: stable
---

# Backend Architecture

The Go backend in `cmd/heyagent` and `internal/` follows a strict four-layer
unidirectional architecture. Lower layers stay blind to higher layers, pure
domain decisions stay outside SQL and HTTP code, and public world state stays
isolated from private user tables.

## Four-Layer Hierarchy <a id="layers"></a>

Dependencies flow strictly downward from `L3` to `L0`.

```text
L3  cmd/heyagent                          (composition root: env, clock, signals, wiring, goroutines)
       │
L2  internal/httpapi                      (HTTP routes, cookies, CSRF Origin, JSON codec, safe status mapping)
       │
L1  internal/db, internal/*/store,        (Postgres SQL/transactions, advisory locks, Flex Gemini, OCI S3)
    internal/genai/gemini,
    internal/photos/objectstore
       │
L0  internal/{auth,budget,letters,world,  (pure domain types, validation, transitions, error codes, formulas)
    photos,memory,persona}
```

| Layer | Directory | Owns | Forbidden imports |
| --- | --- | --- | --- |
| `L0` | `internal/auth`, `internal/budget`, `internal/letters`, `internal/world`, `internal/photos`, `internal/memory`, `internal/persona` | Pure rules, validation, state transitions, typed `E_*` error codes, context fit, image normalization, catalog manifest validation | `os`, `os/exec`, `net`, `net/http`, `database/sql`, `log`, `log/slog`, `crypto/rand`, `math/rand`, `math/rand/v2`, `syscall`, `pgx`, `aws`, `google.golang.org/genai`, `internal/db`, `internal/httpapi`, `internal/genai`, `internal/photos/objectstore`, `internal/*/store`, `time.Now`/`Since`/`Until` |
| `L1` | `internal/db`, `internal/*/store`, `internal/genai/gemini`, `internal/photos/objectstore` | Migrations (`internal/db` has zero domain imports), Postgres queries/transactions, `FOR UPDATE` locking, lease-fenced worker persistence, paid Flex Gemini HTTP client, OCI Object Storage client | `internal/db` cannot import domain packages; non-test `internal/*/store` cannot import `net/http` or `internal/httpapi`; `internal/budget/store` cannot import `internal/letters` |
| `L2` | `internal/httpapi` | Route registration, cookie/session guard, `Origin` CSRF check, multipart/JSON decoding, DTO assembly, explicit HTTP status mapping | `github.com/jackc/pgx`, `database/sql`, `internal/db` (non-test files) |
| `L3` | `cmd/heyagent`, `cmd/doclint` | Env loading, wall clock (`time.Now`), OS signal handling, `personas.All()` wiring, goroutine lifecycle, release/catalog/migrate CLI | Business logic or SQL queries |

## Computation Ownership <a id="computation-ownership"></a>

- Profile field rules live in `internal/auth/profile.go#Profile`.
- Admin budget setting bounds live in `internal/budget/budget.go#ValidateSettings`.
- Letter length/photo bounds (`MaxInputRunes`, `MaxInputPhotos`, `MaxBatchRunes`,
  `MaxBatchPhotos`), merge check (`CanMerge`), inbox/thread progress derivation
  (`JobProgress`), retry/backoff failure policy (`DecideFailure`), and admin job
  transitions (`AdminJobTransition`) live in `internal/letters`.
- World scene validation (`Scene.Valid`), density roll (`DensityForSlot`), and
  admin pause transitions (`AdminPauseTransition`) live in `internal/world`.
- Static 48-photo catalog manifest validation (`ValidateCatalog`) lives in
  `internal/photos/catalog.go#ValidateCatalog`.
- Memory cooldown visibility (`memory.Visible`) is reused by both
  `internal/memory/change.go#Filter` and `internal/letters/store/prompt.go`.
- `internal/httpapi` decodes input, calls L0 validators and L1 stores, and maps
  typed sentinel errors to HTTP responses without touching `pgxpool.Pool`.

## Canonical Error Codes and HTTP Status Mapping <a id="error-and-status"></a>

Each owning L0 package defines typed `ErrorCode` constants (`type ErrorCode string`).

| Constant | Value | Owner | Meaning |
| --- | --- | --- | --- |
| `budget.ErrCodeBudget` | `E_BUDGET` | `internal/budget` | Monthly Flex budget limit exhausted or calls paused |
| `budget.ErrCodeTimeout` | `E_TIMEOUT` | `internal/budget` | Orphaned reservation sweep or model request deadline exceeded |
| `letters.ErrCodeContextOverflow` | `E_CONTEXT_OVERFLOW` | `internal/letters` | Reply input cannot fit within the 12,000-byte budget |
| `letters.ErrCodeGeneration` | `E_GENERATION` | `internal/letters` | Reply Flex generation call failed or returned invalid output |
| `letters.ErrCodeDelivery` | `E_DELIVERY` | `internal/letters` | Scheduled reply delivery transaction failed and backed off |
| `world.ErrCodeWorld` | `E_WORLD` | `internal/world` | World tick Flex generation or scene validation failed |
| `world.ErrCodeWorldConflict` | `E_WORLD_CONFLICT` | `internal/world` | Persona world version changed concurrently during tick generation |
| `world.ErrCodeContextOverflow` | `E_CONTEXT_OVERFLOW` | `internal/world` | World tick prompt exceeded the 4,000-byte limit |

HTTP handlers distinguish domain/authorization misses from database outages:

| Condition | HTTP status |
| --- | --- |
| Invalid request body or L0 validation error | `400 Bad Request` |
| Missing/expired session, invite, or recovery code (`auth/store.ErrDenied`) | `401 Unauthorized` |
| CSRF `Origin` mismatch | `403 Forbidden` |
| Missing or undelivered photo attachment (`letters/store.ErrNotFound`) | `403 Forbidden` (prevents UUID enumeration) |
| Missing thread, note, notification, or persona (`ErrNotFound`) | `404 Not Found` |
| Unique/FK constraint violation or invalid state transition (`ErrConflict`, `budget.ErrLimit`) | `409 Conflict` |
| Database outage, connection failure, or unexpected storage error | `503 Service Unavailable` |

## Locks, Atomicity, and Lease Fencing <a id="locks-and-fencing"></a>

- Lock order stays fixed: `app_settings` -> `persona_world_state` -> `reply_jobs` -> `threads`/`letters`.
- `internal/budget/store/ledger.go#Ledger` serializes reservations, settlements,
  releases, and settings updates under `app_settings FOR UPDATE` without
  importing `internal/letters` or querying `reply_jobs`. Callers wire
  `Ledger.Reevaluate` (`internal/letters/store/resume.go#ResumeBudgetHolds`) in
  `cmd/heyagent/penpals.go` so budget-hold reevaluation runs inside the same
  locked transaction.
- `internal/world/store/activity.go#Sync` performs an unlocked snapshot read
  before entering `FOR UPDATE` so steady-state `GET` requests inside the
  1-minute active window and idle background polls avoid lock contention.
- `internal/letters/store/store.go#GetThread` uses a read-only
  `REPEATABLE READ` snapshot instead of `FOR UPDATE OF t`.
- Every reply and world worker write checks `lease_generation` (and `version`
  for world state) inside the updating statement.

## World Privacy Isolation <a id="world-isolation"></a>

Public world packages (`internal/world` and `internal/world/store`) never import
`internal/letters`, `internal/memory`, `internal/auth`, or `internal/httpapi`.
`internal/world/store/isolation_test.go#TestWorldSQLIsolation` parses the Go AST
of every non-test file under `internal/world/**` and fails if any SQL string
literal references private tables (`users`, `user_profiles`, `user_favourites`,
`threads`, `letters`, `reply_jobs`, `reply_job_inputs`, `letter_photos`,
`letter_notes`, `saved_notes`, `notifications`, `relationship_*`).

## Gemini Flex Client Rules <a id="gemini-client"></a>

- `internal/genai/gemini/client.go#Client` reuses a stored `*http.Client`
  (falling back to a default client with a 15-minute timeout and disabled
  redirects when nil) rather than allocating per request.
- Every call reserves budget via `Ledger.ReserveWith` before sending.
- On failure after reservation where token usage is unknown (timeout, 429, 5xx,
  invalid JSON), `Ledger.Settle` records `status = 'failed'`,
  `settled_micros = NULL` (satisfying the `005_budget.sql` check constraint while
  still charging `reserved_micros` via `COALESCE(settled_micros, reserved_micros)`),
  and the canonical `error_code` (`E_TIMEOUT`, `E_WORLD`, or `E_GENERATION`).

## Automated Enforcement <a id="enforcement"></a>

| Rule | Tool | Location |
| --- | --- | --- |
| L0 pure-core I/O and upward-import bans | `depguard` rule `pure-core` | `.golangci.yml` |
| `internal/db` has zero domain imports | `depguard` rule `db-layer` | `.golangci.yml` |
| `internal/world/**` isolation from private packages | `depguard` rule `world-isolation` | `.golangci.yml` |
| `internal/httpapi` has no `pgx`, `database/sql`, or `internal/db` | `depguard` rule `httpapi-no-db` | `.golangci.yml` |
| `internal/*/store` has no `net/http` or `internal/httpapi` | `depguard` rule `store-no-http` | `.golangci.yml` |
| `internal/budget/store` cannot import `internal/letters` | `depguard` rule `budget-store-isolation` | `.golangci.yml` |
| No `time.Now`, `time.Since`, or `time.Until` outside `cmd/` (and test timing) | `forbidigo` | `.golangci.yml` |
| No private table references in `internal/world/**` SQL literals | AST test `TestWorldSQLIsolation` | `internal/world/store/isolation_test.go` |
