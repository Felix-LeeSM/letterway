---
okf_version: "0.3"
---

# Project

* [Hey Agent](README.md) - 일본어와 영어로 천천히 편지를 주고받는 초대 전용 AI 펜팔 프로젝트.

# Agent Guide

* [heyagent Agent Guide](AGENTS.md) - Root guide for heyagent project shape, directory principles, required reading, hard privacy and cost rules, and development standards.
* [.agents Guide](.agents/AGENTS.md) - Policy for repo-owned agent skills, the PR review subagent contract, and keeping workflow rules in directory-local guides.
* [.github Guide](.github/AGENTS.md) - GitHub Actions boundaries, production Environment secrets, branch policy, and the mandatory PR review gate for heyagent.
* [scripts Guide](scripts/AGENTS.md) - Repository check scripts under scripts/ci that CI and local runs share.
* [tests Guide](tests/AGENTS.md) - Cross-component and Playwright browser verification scripts for layout wrapping, 320px/150% sizing, computed styles, and wide operator views.
* [internal Guide](internal/AGENTS.md) - Go four-layer package map under internal/, pure core and shell isolation rules, and Go testing rules for heyagent.
* [cmd Guide](cmd/AGENTS.md) - Executable entrypoints for the heyagent server binary and the OKF/reference document linter.
* [Persona Catalog Guide](personas/AGENTS.md) - Embedded character sheets for the invitation-only roster.
* [Reply Store Guide](internal/letters/store/AGENTS.md) - Assemble owner-scoped reply inputs, persist threads/notes/notifications, and fence every worker write by lease_generation.
* [Object Storage Guide](internal/photos/objectstore/AGENTS.md) - Keep private upload reservations, static catalog sync, and OCI Object Storage access tied to immutable keys.
* [Public World Guide](internal/world/store/AGENTS.md) - Seed and serialize public persona world state and catalog events without reading private user or letter tables.
* [Database Test Guide](internal/db/dbtest/AGENTS.md) - Create a disposable migrated PostgreSQL schema per test using HEYAGENT_TEST_DSN.
* [Gemini Guide](internal/genai/gemini/AGENTS.md) - Send bounded paid Gemini Flex requests only after a committed budget reservation and settle failures with canonical error codes.
* [Model Integrations Guide](internal/genai/AGENTS.md) - Keep external AI model HTTP clients behind the paid Gemini Flex budget ledger.
* [Budget Store Guide](internal/budget/store/AGENTS.md) - Serialize Gemini Flex ledger reservations, settlements, releases, and settings changes under the app_settings lock.
* [Budget Guide](internal/budget/AGENTS.md) - Calculate maximum Flex reservations and select eligible waiting tasks.
* [Account Store Guide](internal/auth/store/AGENTS.md) - Persist registration, login, passkey credentials, profiles, admin codes, and sessions in PostgreSQL.
* [HTTP Guide](internal/httpapi/AGENTS.md) - Handle HTTP routes, session cookies, CSRF origin checks, and safe error-to-status mapping without direct database access.
* [Authentication Guide](internal/auth/AGENTS.md) - Keep token hashing and session policy independent of transport.
* [Photo Guide](internal/photos/AGENTS.md) - Normalize JPEG uploads and authorize conditional photo reads.
* [Memory Guide](internal/memory/AGENTS.md) - Validate relationship updates against scoped letter sources and owned records.
* [Letter Guide](internal/letters/AGENTS.md) - Validate outgoing letters and preserve order under context limits.
* [World Guide](internal/world/AGENTS.md) - Calculate fixed world slots, retry state and local delivery times.
* [Persona Guide](internal/persona/AGENTS.md) - Validate static character sheets and restrict prompt disclosure.
* [Database Guide](internal/db/AGENTS.md) - Forward migrations and isolated PostgreSQL tests for Hey Agent.
* [web Guide](web/AGENTS.md) - SvelteKit static frontend for heyagent, covering build output, Biome, svelte-check, and Vitest gates, UI rules, the pure domain layer, and web testing specifics.
* [Web Platform Adapters Guide](web/src/lib/platform/AGENTS.md) - Thin HTTP transport, typed domain apiClient, WebAuthn Passkey, localStorage draft, and browser image-resize adapters under web/src/lib/platform/.
* [UI Primitives Guide](web/src/lib/components/ui/AGENTS.md) - Domain-blind shadcn-svelte primitive catalog, data-slot and Cool Sage token rules, and ModalDialog ownership under web/src/lib/components/ui/.
* [Web State Controllers Guide](web/src/lib/state/AGENTS.md) - Svelte 5 Runes state controllers with injected I/O dependencies and derived ViewModels under web/src/lib/state/.
* [Web Screens Guide](web/src/lib/screens/AGENTS.md) - Single-role declarative screens composed strictly from shadcn-svelte UI primitives under web/src/lib/screens/.

# Subdirectories

* [docs](docs/index.md) - Plans, architecture decisions, runbooks, and work notes.
