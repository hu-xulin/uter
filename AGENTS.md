# UAP Agent Entry Point

## 1. Governance Authority

UAP is the autonomous engineering governance and execution platform for this repository.

The authoritative UAP specifications are located in `.uap/`.

Before executing engineering tasks, agents MUST:

1. Read `.uap/README.md`.
2. Read `.uap/config/specification-registry.yaml`.
3. Read `.uap/config/agent-registry.yaml`.
4. Read `.uap/config/permission-policy.yaml`.
5. Read the specifications relevant to the assigned task.
6. Use the registered execution workflows and validators.

## 2. Execution Rules

- Work in the existing local `main` workspace.
- Do not create or switch Git branches.
- Preserve all existing user changes.
- Use only `Uter` / `uter` for the project name; never introduce the one-extra-`t` misspelling in code, docs, UI copy, task descriptions or commit messages. `scripts/check-project-spelling.mjs` is the blocking guard.
- Never use destructive Git operations to clean the workspace.
- Do not claim an operation succeeded without actual tool evidence.
- Do not mark a task complete without its acceptance checks.
- Do not bypass quality gates.
- Do not delete tests to obtain a passing result.
- Do not silently weaken security or validation rules.

## 3. Task Contract

Every task must have:

- Unique task ID.
- Objective and scope.
- Relevant specification IDs.
- Dependencies.
- Permission requirements.
- Expected outputs.
- Acceptance criteria.
- Evidence references.

Every task result must report:

- Status.
- Summary.
- Changed files.
- Commands executed.
- Validation results.
- Evidence references.
- Remaining risks or blocked items.

## 4. Security

Default to least privilege.

Production deployment, production database writes, real payment, real refunds, secret export, force push, branch creation and destructive Git operations are denied.

Use simulated financial operations and isolated test environments.

## 5. Quality

All relevant code changes must undergo:

- Code review.
- Automated testing.
- Security validation.
- Quality gate validation.

Critical failures block completion.

## 6. Recovery

Persist task state and evidence.

Resume interrupted tasks only after checking existing side effects.

Do not repeat non-idempotent operations.

## 7. Final Status

Use only evidence-backed statuses:

- NOT_BUILT
- PARTIALLY_BUILT
- IMPLEMENTED_NOT_VERIFIED
- PARTIALLY_VERIFIED
- FULLY_VERIFIED
- FULLY_OPERATIONAL
- BLOCKED
- FAILED

Never fabricate PASS or FULLY_OPERATIONAL.

## 8. Coexistence with Existing Repository Rules

This file intentionally preserves the repository's original binding conventions
in full below. UAP does not replace `AGENTS.md` project conventions,
`web/AGENTS.md`, `docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md`, `docs/design-system/UDS-8.0.0-FINAL-IMPLEMENTATION-AND-ACCEPTANCE-REPORT.md`,
`scripts/verify-all.sh` or `.github/workflows/ci.yml`. Where rules differ, the
stricter rule wins.

The retired AES/UAES governance system is not a dependency of UAP. UAP lives
entirely inside `.uap/`. Use the local entry point for evidence-backed state:

```bash
./uap status
./uap doctor
./uap validate --all
./uap test --all
./uap report
```

A document, a file's existence, or a generated report alone never proves that a
capability is operational. Only a real command with a real exit code and
persisted evidence does.

---

# AGENTS.md — Project Conventions for uter

DO NOT send optional commentary

## Overview

This is an AI API gateway/proxy built with Go. It aggregates 40+ upstream AI providers (OpenAI, Claude, Gemini, Azure, AWS Bedrock, etc.) behind a unified API, with user management, billing, rate limiting, and an admin dashboard.

## Tech Stack

- **Backend**: Go 1.27.3 (see each module’s `go.mod`), Gin web framework, GORM v2 ORM
- **Frontend**: React 19, TypeScript, Rsbuild 2, TanStack Router/Query/Table, Zustand, Base UI, Tailwind CSS 4
- **Databases**: SQLite, MySQL, PostgreSQL for the primary database (all three must be supported); a separately configured log database also supports ClickHouse
- **Cache**: Redis (go-redis) + in-memory cache
- **Auth**: Browser sessions, API tokens and personal access tokens, JWT, WebAuthn/Passkeys, TOTP, OAuth/OIDC; Casbin authorization in `service/authz/`
- **Extensions**: JavaScript task plugins executed by Sobek; Electron desktop wrapper
- **Frontend package manager**: Bun (preferred over npm/yarn/pnpm)

## Architecture

- The Go gateway handles management APIs, upstream relay, billing, and background tasks across `router/`, `middleware/`, `controller/`, `service/`, `model/`, and `relay/`.
- `relaykit/` is an independent Go module for protocol DTOs and conversions; transport, authentication, database access, and billing stay in the host.
- JavaScript task plugins live in `plugins/tasks/`, run through `pkg/jsplugin/`, and integrate with host task polling and settlement.
- `web/` is the React frontend (see `web/AGENTS.md`); `electron/` is the desktop wrapper.

## Internationalization (i18n)

### Backend (`i18n/`)

- Library: `nicksnyder/go-i18n/v2`
- Languages: en, zh

### Frontend (`web/src/i18n/`)

- Library: `i18next` + `react-i18next` + `i18next-browser-languagedetector`
- Languages: en (base), zh (fallback), zh-TW, fr, ru, ja, vi
- Translation files: `web/src/i18n/locales/{lang}.json` — flat JSON, keys are English source strings
- Usage: `useTranslation()` hook, call `t('English key')` in components
- CLI tools: `bun run i18n:sync` (from `web/`)

### Mandatory multilingual rule for UI copy only (2026-12-06, user directive; narrowed same day)

**Multilingual support applies ONLY to user-facing text in the Uter frontend/backend UI. All `.md` documents need Chinese only — do not produce multilingual summaries or translations of markdown reports.**

- **Scope — UI copy (multilingual required)**: every new user-facing string (labels, buttons, tooltips, empty/loading/error states, unavailable-status reasons, toast/notification messages, constants holding enum/status text) must be added to the flat English-source key set in `web/src/i18n/locales/en.json` and rendered through `t()`. All seven locales (`en`, `zh`, `zh-TW`, `fr`, `ru`, `ja`, `vi`) must carry the key before the change is considered complete; never leave translation for a follow-up. Backend user-facing messages must likewise go through `i18n/` (`en` + `zh`).
- **Scope — documents (Chinese only)**: every newly created report, SOP, guide, audit, evidence or other `.md` document needs a Chinese version only. Do not generate multilingual summaries or translated counterparts for markdown documents; a single Chinese markdown report is complete.
- **Gate**: `bun run lint` (runs `scripts/check-i18n-keys.mjs`) and `bun run i18n:check` must pass for frontend copy; verify the new key exists in all seven locale files. A missing UI translation is a blocking defect, not a cosmetic follow-up.
- **Evidence**: report the exact locale files changed and the i18n gate exit code for UI copy changes. Do not claim a UI feature complete while any supported language is missing.

## AI Agent Operating Discipline (Mandatory)

These six rules govern every AI-assisted change in this repository. They bind
any agent or assistant editing code here, regardless of which tool drives the
session, and they take precedence over convenience. Violating any one of them
makes the work invalid even if the code itself compiles.

### 1. Rule Auto-Loading

Load the governing rules **before** acting, not after something breaks. Read the
right scope every time:

| Scope | Authoritative file |
|---|---|
| Repository-wide | `AGENTS.md` (this file) |
| Shared project context (all AI accounts and clients) | `.agents/context/PROJECT-CONTEXT.md` (index) + `.agents/context/PROJECT-CONTEXT-DETAIL.md` (on demand) — the only git-tracked project memory; account-private memories are local caches, not facts |
| Frontend (`web/`) | `web/AGENTS.md` |
| Design system / typography / color / components / interaction | `docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md` + `docs/design-system/TOKEN-MANIFEST.json` + `docs/design-system/35-DESIGN-GOVERNANCE-STANDARD.md` (**UDS 8.0.0 is the sole design-system authority**, `ACCEPTANCE_READY`, `accepted: false`; do not claim final acceptance. There is no parallel design-system authority or second Token source; all UI follows UDS 8.0.0 and the TOKEN-MANIFEST-derived `--ds-*` bridge) |
| Domain standards (product / architecture / API / database / payment / billing / security / cross-platform / delivery / lifecycle) | `.uap/SPECIFICATION-INDEX.md` + the applicable registered specification in `.uap/config/specification-registry.yaml` |
| Engineering quality standards (code review / testing / auto-fix / quality gate) | `.uap/quality/UAP-05-001-QUALITY-ENGINEERING.md` through `UAP-05-004-QUALITY-GATES.md`, enforced by registered UAP executors and validators |

Re-read them when you **start a new session**, **switch to a different task**,
or **descend into a subdirectory that has its own `AGENTS.md`**. Never rely on
recollection of rules from a previous session — context is rebuilt fresh each
time, and remembered rules are exactly how regressions get reintroduced.

**Shared startup handshake (mandatory for every AI account and client —
WorkBuddy, Claude Code, Qoder, and others).** All clients must reach the same
project facts from repository-tracked files, not from account-private memory:

1. Read this `AGENTS.md` in full with the Read tool (never rely on `@AGENTS.md`
   inlining, a summary, or recollection).
2. Read `.agents/context/PROJECT-CONTEXT.md`; load
   `.agents/context/PROJECT-CONTEXT-DETAIL.md` only for entries marked "details".
3. Run the state handshake: `git status --short` (identify concurrent WIP; never
   fold it into your work) and `./uap status` (governance state).
4. Read `web/AGENTS.md` before touching `web/`, and `.agents/rules/billing.md`
   before billing/payment work.

Client entry points mirror this order: `CLAUDE.md` (Claude Code) and
`.qoder/rules/uter-context.md` (Qoder). Account-private stores — WorkBuddy cloud
profile, `~/.workbuddy/user-*/MEMORY.md`, `.workbuddy/memory/`,
`.workbuddy-ai/memory/`, Qoder Memory (`~/.qoder/memory/`) — are local caches
only and MUST NOT be treated as the source of project facts. They contain
redacted-only credentials and commercial terms that must never enter git.

**Specification routing (mandatory).** UAP is the current formal engineering
governance and execution system: `.uap/` owns domain specifications, machine
registries, execution, validation and evidence; `.uap/SPECIFICATION-INDEX.md`
and `.uap/config/*.yaml` are the binding indexes. This file retains the
project-level constraints that UAP does not replace (payment/billing/auth,
database compatibility, safety invariants), and `web/AGENTS.md` retains the
frontend-specific constraints. The retired AES/UAES corpus (`docs/ai-specs/`,
`uaes/standards/`) is not a runtime dependency and must not be reintroduced;
there is no "pending standard system" transition state. UDS 8.0.0 is the sole
design-system source of truth (`docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md`,
`docs/design-system/35-DESIGN-GOVERNANCE-STANDARD.md`), remains
ACCEPTANCE_READY / accepted=false, and runtime color authority for new UI is the
TOKEN-MANIFEST-derived `--ds-*` bridge. UDS 8.0.0 is the only design system; no other version or compatibility layer may be introduced.
Payment/billing/auth work must still follow the "Billing safety invariants",
"Authentication Security (OWASP Mandatory)" and "Database compatibility"
sections of this file.

### 2. Automated Quality Gates

Never substitute manual inspection for a gate that already exists, and never
declare work done while an applicable gate is red. Non-zero exit is a stop
condition, not a warning.

- **Everything at once**: `./scripts/verify-all.sh` (add `--quick` to skip slow suites)
- **Go**: `gofmt -l .`, `go vet ./...`, `make test`; golangci-lint v2（gofmt/govet/ineffassign/unused/staticcheck，CI 只拦新增问题，存量基线 121 项分批清理；本地可用 `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` 后 `golangci-lint run`，v1.64.8 与 Go 1.27.3 不兼容勿用）
- **Frontend** (run from `web/`): `bun run typecheck`, `bun run lint`, `bun run test`, `bun run lint:design:strict`, `bun run copyright:check`, `bun run build:check`

The same set runs in CI (`.github/workflows/ci.yml` and
`release-gate.yml`). "It should pass CI" is not a claim — run it.

### 3. Verification Evidence

A completion report is valid **only** when it carries evidence. Every report
must state, explicitly:

1. The **exact commands executed** (copyable), not "I ran the checks".
2. **Actual results**: exit codes, pass/fail counts, and the names of any failing tests.
3. The **files changed**, listed by path.
4. **Known failures or skipped items** — never silently omitted, never rounded away.

Claims such as "已检查", "tests passed", "consistent with the spec", or "looks
correct" are rejected and treated as incomplete work. If a gate was not run, say
so and label the result unverified.

### 4. Change Protection

- **Inspect before editing**: run `git status --short` first and note what was
  already dirty. This repository routinely carries concurrent work in progress;
  never fold pre-existing modifications into your own commit.
- **Stage explicitly**: `git add <path>` only. `git add -A` / `-u` is forbidden.
  Review with `git diff --cached --name-status` before committing.
- **P09 / P10 separation**: P09 Quality Engineering *proves* whether engineering quality meets requirements (test strategy, execution, defect closure, metrics, quality gates); P10 Security & Reliability *defines* the security and reliability requirements the system must meet. Security testing is required by P10 and executed/recorded by the P09 test system. Neither substitutes for the other. The boundary is defined by `.uap/quality/UAP-05-001-QUALITY-ENGINEERING.md` and `.uap/security/UAP-06-001-APPLICATION-SECURITY.md`; it is enforced by UAP's registered validators and the repository quality gates, not by a standalone boundary-check script.
- **No destructive shell operations**: never `rm -rf`, never `git clean -fd`.
  Remove files via the OS trash/recycle mechanism, in batches of at most 10,
  verifying after each batch.
- **Never stage secrets or local state**: `.env`, `*.db` / `-shm` / `-wal`,
  `logs/`, build artifacts must not enter commits, code, or documentation.

### 5. Orchestrator Discipline (Mandatory)

The full UAP orchestration chain — `final-remediation-run.mjs`, `uap test --all`,
`uap validate --all`, `uap build`, `verify-visual`, and the isolated-stack flows —
is a **milestone gate, not a per-change gate**. It is never a git hook and must
never be inserted into the commit loop.

- **Default to lightweight verification per change.** Use §2 gates plus targeted
  tests: `gofmt -l`, `go vet`, `go test` on touched packages (with `-count=1` for
  flaky cases); from `web/`, `bun run typecheck|lint|test|lint:design:strict|copyright:check|build:check`;
  and the specific E2E/visual spec covering the change. That is sufficient to
  commit. Do not withhold or delay a commit waiting on a full orchestration run.
- **Run the orchestrator only at an explicit milestone** (release candidate,
  acceptance review) or when the user asks for it by name. Announce the estimated
  cost first; it serially runs build + self-tests + validators + isolated-stack
  E2E/visual (10+ minutes) and rewrites hundreds of evidence/report/state files.
- **Never poll, wait on, or re-run a stalled orchestrator** to make progress. If a
  run is slow or fails at the orchestration layer (batch drift, stale HEAD,
  `--no-stack` mode), stop it, report the code-level gate evidence, and continue
  with commits. An orchestration-layer failure is not a code regression.
- **Clean up after every orchestrator run in the same task.** Delete the
  timestamped evidence batches it generates — `UAP-EV-<timestamp>-*`,
  `UAP-EV-TEST-*`, `UAP-RREPAIR-*`, and `repair-sandbox/backups/` — keeping only
  evidence that is strongly referenced by a tracked test or required by the
  acceptance batch. Never let these runtime artefacts enter a commit.
- **A consistent evidence batch is not a PASS.** Treat orchestrator verdicts as
  advisory (BLOCKED / NOT_VERIFIED are honest states); authoritative per-change
  results are the lightweight gates and targeted tests actually executed.

### 6. Root Cause and Repository-Wide Sweep (Mandatory)

**6.1 Every bug must be traced to its root cause and fixed completely.** Never
stop at the symptom, add a special-case workaround, or patch only the reported
instance. Establish the root cause with evidence (reproduce → locate → fix →
regression-verify), then fix the source so the same problem cannot recur. Add a
targeted test or guard that fails on the original defect. A fix that merely
makes the visible case pass without addressing the shared source is rejected.

**6.2 One reported problem triggers a repository-wide sweep.** When the user
reports a defect — especially by screenshot of a single card/component — treat
it as one instance of a class, not the only instance. Before reporting done,
enumerate every analogous component, card, page, channel, model, and rule path
across the whole Uter codebase and check them all against the same criterion.
Fix every matching occurrence in the same pass; do not wait for the user to
report each one individually (they cannot screenshot every case). The completion
report must list the sweep scope, the analogous objects checked, and the result
for each — "fixed the one shown" is incomplete work.

## Rules

### Common Code Quality

- New code should stay direct and readable. Prefer early returns, clear branches, and well-named local variables to deep nesting or layered control flow.
- Minimize nested function definitions. Use them only when required by a callback API or when keeping the closure local is clearly simpler than adding another symbol.
- Avoid adding package-level or module-level helper functions that have only one caller and do not express a stable business concept. Inline that logic at the call site instead.
- A separate function is appropriate when it represents reusable behavior, a required interface/framework callback, an exported API, a test fixture, or complex business logic that deserves direct tests.
- If a single-use helper is kept, its name must describe a durable domain concept rather than a mechanical step extracted only to shorten the caller.

### Authentication Security (OWASP Mandatory)

- Any implementation, modification, or review involving authentication-related flows MUST comply with the applicable requirements of the latest stable [OWASP Application Security Verification Standard (ASVS)](https://owasp.org/www-project-application-security-verification-standard/) and the relevant [OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/). This applies to both backend and frontend changes, including registration, login/logout, password changes and recovery, email verification, MFA, WebAuthn/Passkeys, OAuth/OIDC, account linking/unlinking, sessions, JWTs, API credentials, and re-authentication for sensitive actions.
- Before changing these flows, read the applicable OWASP guidance, starting with the [Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html) and [Session Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html). Consult the password storage, forgot password, MFA, OAuth, and CSRF guidance when those mechanisms are involved. Identify the applicable controls before implementation; existing code is not a justification for retaining or introducing an insecure pattern.
- Enforce security controls on the server. Apply the relevant requirements for credential storage and transport, resistance to account enumeration and brute force, CSRF and replay protection, token/challenge expiry and single use where required, protocol-specific verification, session rotation and invalidation, and re-authentication for sensitive account changes. Frontend checks MUST NOT substitute for server-side enforcement, and recovery or alternative login paths MUST NOT bypass the required authentication assurance.
- Authentication audit events MUST exclude passwords, verification codes, recovery codes, private keys, and usable session or authentication tokens. Record enough non-secret context to investigate authentication failures and sensitive account changes.
- Verify affected security controls with focused regression tests, including applicable failure, expiry, replay, and bypass cases, following the existing backend/frontend test conventions. Record the OWASP references (including the ASVS version and requirement IDs when used), validation performed, and any unresolved gaps in the change summary or PR description. Do not claim compliance or completion while an applicable security requirement remains unmet or unverified.


### Backend Rules

**Modern Go conventions:** Apply these conventions to new or modified Go code, including tests and `relaykit/`, when they preserve behavior and improve readability. Use the Go version declared in the relevant module's `go.mod` as the compatibility baseline.

- Use `any` instead of `interface{}`, including map values, slice elements, parameters, and return types.
- For fixed-count loops, prefer `for i := range n`, or `for range n` when the index is unused. For slice indices, prefer `for i := range items`. Keep conventional loops when the bound changes during iteration or the loop needs a different start or step.
- When split results are only traversed once without indexing or reuse, prefer `strings.SplitSeq` or `bytes.SplitSeq` over allocating a slice with `Split`.
- Use `strings.Cut` when splitting at the first separator, and `strings.CutPrefix` / `strings.CutSuffix` when checking and removing a prefix or suffix. Avoid separate searches and manual slicing for the same operation.
- Use `slices.Contains` / `slices.ContainsFunc` for membership checks and `slices.Sort` for natural ordering of ordered element types instead of equivalent hand-written loops or sort callbacks.
- Use `maps.Copy` for shallow map copies and merges. Initialize the destination as needed, and preserve nil-versus-empty behavior and the order in which later values overwrite earlier ones. It does not replace a deep copy.
- Use built-in `min` / `max` for simple bounds instead of equivalent conditional assignments. Preserve numeric semantics; these functions do not prevent overflow in their arguments or replace billing validation and safe quota conversion.
- Use `strings.Builder` for repeated string concatenation in loops; retain direct concatenation for simple fixed expressions.
- Use `reflect.TypeFor[T]()` when the type is known statically, and `reflect.Pointer` instead of `reflect.Ptr`. Keep `reflect.TypeOf` when the dynamic type of a value is required.
- Prefer `sync.WaitGroup.Go` for the standard `Add(1)` / goroutine / deferred `Done()` pattern when its lifecycle and panic contract apply. Preserve existing recovery behavior; the function passed to `Go` must not panic.
- Remove redundant loop-variable copies such as `tc := tc` when they exist only for pre-Go-1.22 closure capture. Retain copies needed for actual snapshot semantics or variables assigned outside the loop.
- Remove ineffective `omitempty` tags on non-pointer struct fields only after confirming the active JSON encoder preserves the same output. Do not change field types or omission behavior as part of a style cleanup; optional relay scalar fields must still follow the pointer rules below.
- Format modified Go files with `gofmt` and remove unused imports after these changes.

**relaykit module independence:** The `relaykit/` Go module MUST remain independently buildable.

- Code under `relaykit/` MUST NOT import or depend on packages from the root `uter` module, or rely on root-only configuration, generated files, or workspace wiring.
- Any change affecting `relaykit/` or its public APIs MUST be verified with `cd relaykit && GOWORK=off go build ./...`; a successful root-module build is not sufficient.

**tokenkit/tokenkit module independence:** `tokenkit/tokenkit/` is a separately declared Go module with its own `go.mod`, `go.sum`, source, and tests. It is not covered by `tokenkit/...` in the parent module.

- Changes under `tokenkit/tokenkit/` MUST be verified independently with `cd tokenkit/tokenkit && GOWORK=off go vet ./... && GOWORK=off go test ./... && GOWORK=off go build ./...`.
- The module MUST be included in repository module inventory, UEQE, CI test/build/vet, race testing where supported, and vulnerability scanning.
- Do not change its declared module path or merge it into the parent module without an approved architecture decision.

**JSON package:** In the root Go module, all JSON marshal/unmarshal operations MUST use the wrapper functions in `common/json.go`:

- `common.Marshal(v any) ([]byte, error)`
- `common.Unmarshal(data []byte, v any) error`
- `common.UnmarshalJsonStr(data string, v any) error`
- `common.DecodeJson(reader io.Reader, v any) error`
- `common.GetJsonType(data json.RawMessage) string`

Do NOT directly import or call `encoding/json` in business code. `json.RawMessage`, `json.Number`, and other type definitions from `encoding/json` may still be referenced as types, but actual marshal/unmarshal calls must go through `common.*`.

Inside `relaykit/`, use `kitutil.*` from `relaykit/relayconvert/kitutil/json.go`, never host `common`. Direct encoder calls belong only in codec implementations.

**Database compatibility:** All database code MUST work with SQLite, MySQL >= 5.7.8, and PostgreSQL >= 9.6 simultaneously.

- Any change that can affect database behavior MUST be verified before the work is considered complete. This includes ORM/database-driver dependency changes, connection/DSN/protocol or prepared-statement configuration, models and GORM tags, migrations and `AutoMigrate`, constraints and indexes, `Scanner`/`Valuer`/serializer behavior, raw SQL, transactions, and row locking.
- Required database verification MUST exercise real SQLite, MySQL, and PostgreSQL instances. Unit tests, mocks, a successful build, code inspection, or testing only one dialect are not substitutes. Use at least one supported version of each engine; changes that depend on version-specific behavior must also cover the minimum supported version.
- Treat GORM core and its database dialect/driver packages as a compatible version set. Any change to one of them requires checking upstream compatibility and running the complete three-database verification matrix; do not upgrade only the core package and infer that existing drivers remain compatible.
- Schema or migration changes MUST be tested both on a fresh database and by upgrading a representative database created by the latest released version. Run startup/migration at least twice to prove idempotency, and verify that existing data, indexes, constraints, and uniqueness guarantees are preserved. Cover the separately configured log database when the affected path is shared with or used by it.
- Record the exact database versions, commands, and results in the final handoff or pull request. If any required database verification cannot be run, report the blocker explicitly and do not claim the change is database-compatible or complete.
- Prefer GORM methods (`Create`, `Find`, `Where`, `Updates`, etc.) over raw SQL.
- Let GORM handle primary key generation; do not use `AUTO_INCREMENT` or `SERIAL` directly.
- Standard `SELECT ... FOR UPDATE` row locks built with GORM query methods in `model/` MUST use `lockForUpdate(tx)`. Do not use the legacy GORM v1 pattern `tx.Set("gorm:query_option", "FOR UPDATE")`, because GORM v2 silently ignores it and no lock is acquired. Do not duplicate `clause.Locking{Strength: "UPDATE"}` at call sites; the shared helper emits `FOR UPDATE` for MySQL/PostgreSQL and skips it for SQLite, where the syntax is unsupported. Dialect-specific locking with different semantics (for example, a MySQL next-key/gap lock) may use raw SQL only behind explicit database-type branches with valid fallbacks for every supported database.
- When raw SQL is unavoidable, account for dialect differences:
  - PostgreSQL uses `"column"` quoting, while MySQL/SQLite use `` `column` ``.
  - Use `commonGroupCol`, `commonKeyCol` from `model/main.go` for reserved-word columns like `group` and `key`.
  - Use `commonTrueVal`/`commonFalseVal` for boolean values.
  - Use `common.UsingMainDatabase(...)` for primary database branches and `common.UsingLogDatabase(...)` for log database branches.
- Do not use database-specific features without cross-DB fallback, including MySQL-only functions, PostgreSQL-only operators, SQLite-unsupported `ALTER COLUMN`, or database-specific JSON column types without a `TEXT` fallback.
- Migrations must work on all three databases. For SQLite, use `ALTER TABLE ... ADD COLUMN` instead of `ALTER COLUMN` (see `model/main.go` for patterns).
- Avoid GORM boolean default tags such as `gorm:"default:true"` when the default is a business rule already enforced by code. MySQL and PostgreSQL can normalize boolean defaults differently, causing GORM `AutoMigrate` to repeatedly issue `ALTER TABLE` on restart. Prefer setting these defaults in request/model normalization, hooks, constructors, or service logic; do not replace `default:true` with `default:1` unless the behavior is verified across SQLite, MySQL, and PostgreSQL.

**Relay and provider behavior:**

- When implementing a new channel, confirm whether the provider supports `StreamOptions`; if supported, add the channel to `streamSupportedChannels`.
- For request structs parsed from client JSON and re-marshaled to upstream providers, optional scalar fields MUST use pointer types with `omitempty` (for example, `*int`, `*uint`, `*float64`, `*bool`).
- Preserve explicit zero values in upstream relay request DTOs: absent client JSON fields must become `nil` and be omitted, while explicit `0`, `0.0`, or `false` values must remain non-`nil` and be sent upstream.
- Avoid non-pointer scalars with `omitempty` for optional request parameters, because zero values will be silently dropped during marshal.

**JavaScript task plugins (mandatory):**

- Before implementing, modifying, or reviewing JavaScript task plugins or their host API/runtime, MUST read [Task Plugin API v1](docs-dev/plugin-api/v1.md), including its description writing and translation conventions. When changing the plugin contract, also check `docs-dev/plugin-api/v1.schema.json` and `docs-dev/plugin-api/v1.d.ts` for consistency.
- For numeric billing fields in `usageSchema` and `usageProfiles[].schema`, `description` MUST name the **billing subject + unit price**, because it labels the price input in the UI. For example, `image_count` uses `Image generation unit price` / `图片生成单价`, not `Generated image count` / `生成图片张数`; `seconds` uses `Video generation unit price` / `视频生成单价`. The field value remains a usage quantity, not a price.
- Put units in `unit`. Keep protocol limits, usage sources, defaults, estimation, and settlement details in code comments or technical documentation. Descriptions must be short, equivalent across languages, and free of numeric prices and trailing punctuation. Follow the API document's separate wording rules for actions, booleans, and other enum conditions.
- Review metadata wording explicitly before completing plugin work. These are authoring requirements; successful compilation, schema validation, or tests do not verify that descriptions follow them.

**Billing expression system:** When working on tiered/dynamic billing (expression-based pricing), MUST read `pkg/billingexpr/expr.md` first. It documents the design philosophy, expression language, full architecture, token normalization rules, quota conversion, and expression versioning. All billing expression changes must follow that document.

**Built-in model pricing:** New built-in model prices MUST be defined as self-contained billing expressions in `setting/billing_setting/builtin_billing.go`, using real USD per million tokens. Do not add new built-in prices to the legacy model/completion/cache ratio tables. Preserve explicit administrator pricing overrides. Existing legacy prices are migrated only when explicitly requested. Verify published prices and cover applicable context-length thresholds and cache categories.

**Billing safety invariants:** Quota/billing code MUST never produce a negative charge (a credit) from arithmetic overflow or unvalidated input. Apply defense in depth:

- Every user-controlled quantity that becomes a billing multiplier (image `n`, video `seconds`/`duration`, resolution/quality ratios, batch counts) MUST be bounded before it reaches quota calculation. Reject out-of-range values at request validation with a 400. Existing bounds: `dto.MaxImageN` for image generation count, `relaycommon.MaxTaskDurationSeconds` for task video duration, `maxTokensLimit` (`relay/helper/valid_request.go`) for `max_tokens`-family fields on every relay format (OpenAI, Claude, Gemini, Responses). Reuse these constants instead of introducing new ad hoc limits for the same concepts. When adding a new relay format or request DTO, bound its max-tokens and count fields in its validator from day one.
- Watch for validation bypass paths: passthrough fields (e.g. `Extra["parameters"]`), task `metadata` maps, and multipart form fields can carry the same quantities around the standard DTO validation. Any adaptor that reads a multiplier from such a path must enforce the same bound (or clamp) locally.
- Durations parsed from media metadata are user/upstream-controlled too: audio file headers (transcription token counting, TTS response duration) and upstream deduction numbers (e.g. Kling `FinalUnitDeduction`) can claim absurd values. Convert them with saturation before they become token counts.
- Never convert a computed quota or token count to `int` with a bare cast like `int(float64(quota) * ratio)`, `int(math.Round(...))` on unbounded input, or `int(decimal.IntPart())`. All quota rounding/conversion is centralized in `common/quota_math.go`; use those helpers: `common.QuotaFromFloat` (truncating) for float products, `common.QuotaRound` (half-away-from-zero) where rounding is intended, and `common.QuotaFromDecimal` for decimal products. `billingexpr.QuotaRound` delegates to `common.QuotaRound`. Do not reintroduce local conversion helpers or bare casts. Single-request saturation stays at the int32 boundary so batch accumulation cannot approach 64-bit wraparound; wallet/top-up conversion uses `common.WalletQuotaFromDecimalStrict` with the JavaScript-safe `common.MaxWalletQuota` boundary. Every clamp/NaN fallback is logged via `common.SysError`.
- Saturation events are also audited: each helper has a `*Checked` variant (`common.QuotaFromFloatChecked` / `QuotaRoundChecked` / `QuotaFromDecimalChecked`) that additionally returns a `*common.QuotaClamp` when clamping occurred. Billing paths that compute a charge capture that clamp onto `relayInfo.QuotaClamp` (or thread it into task settlement) and, right before writing the consume/task log, call `attachQuotaSaturation` (in `service/log_info_generate.go`) which nests the marker under the log's `other.admin_info.quota_saturation` and emits a request-correlated `logger.LogWarn`. Nesting under `admin_info` makes it admin-only for free (non-admin log views strip `admin_info`). When adding a new billing path, use the `*Checked` variant and surface the clamp the same way so the anomaly stays auditable in both the admin log UI and backend logs.
- Multiplier maps go through `types.PriceData.AddOtherRatio`, which rejects non-positive, NaN, and +Inf ratios. Do not write to `PriceData.OtherRatios` directly, and do not weaken these guards.
- Pre-consume (预扣费) and settle (结算/差额) must both be safe: a saturated oversized quota must fail pre-consume with insufficient-quota, never silently wrap. When adding a new billing path (new relay format, new task platform, new adjustment hook), trace the full chain — validation → EstimateBilling/OtherRatios → quota conversion → pre-consume → settle/refund — and confirm each step preserves these invariants.
- Fields parsed into unsigned types (`*uint`) accept huge positive JSON numbers (e.g. `18446744073686646784`, a wrapped negative); a `>= 0` check is not sufficient, an upper bound is mandatory.
- Regression tests for these invariants belong with the boundary they protect (request validators, converter helpers). See `relay/helper/openai_image_request_test.go`, `relay/common/relay_utils_test.go`, and `common/quota_math_test.go` for the expected style.

**Backend test quality:** Backend tests must protect real behavior, API contracts, billing/accounting invariants, data compatibility, or regression paths.

- **Do not scatter tests for a small change:** For a focused feature or fix, extend an existing suitable test file first. If a new test file is necessary, add at most one and consolidate the key regression cases there. MUST NOT create separate test files for the same small feature across `controller/`, `service/`, `setting/`, or other layers merely because its call chain crosses those layers. Do not repeat fixtures and assertions at each layer. Keep the cases compact and focused on observable behavior; the number of production files touched is not a reason to add more test files.
- Do not add tests that only improve coverage numbers, prove that code happens to run, or lock in implementation details without a user-visible or cross-module contract.
- Avoid fake fuzz/stress/smoke/performance tests built from random inputs, large loop counts, sleeps, timing comparisons, or log-only assertions.
- Avoid duplicate tests that exercise the same branch with different names but no new invariant.
- Avoid tests that force incorrect provider/protocol semantics into production code.
- Avoid tests that assert private constants, select-field lists, helper internals, or file layout when observable behavior is already covered elsewhere.
- Prefer deterministic table tests with explicit inputs and exact expected outputs.
- When tests need database, request context, user group, settings, or cache state, initialize that state explicitly inside the test fixture.
- New or substantially rewritten Go backend tests MUST use `github.com/stretchr/testify/require` for setup and fatal assertions, and `github.com/stretchr/testify/assert` for non-fatal value checks.
- Avoid hand-written assertion helpers unless they encode a reusable project-specific invariant.
- When cleaning tests, preserve meaningful regression coverage. If a deleted test covered a real contract indirectly, replace it with a smaller test that asserts that contract directly.

**Documentation files:**

- Do NOT add new files under `docs/` or any of its subdirectories unless the user explicitly requests it.
- Do NOT create or generate documentation files in this repository's plugin directories under `plugins/`, including `plugins/tasks/<plugin>/` and their subdirectories. This includes README files, changelogs, usage guides, and other documentation files, regardless of format.
- **Before creating any report/evidence/audit document, read `.uap/evolution/UAP-09-003-DOCUMENT-LIFECYCLE-GOVERNANCE.md` (mandatory).** Every document must have a classification, a canonical directory (formal docs → `docs/`/`docs-dev/`, verification reports → `reports/`, UAP evidence → `.uap/evidence/`), a dated identity, a retention period, and synchronized references. One-off reports, backups, debug artifacts and stale drafts must never accumulate in the repository root; clean them up (recoverably, via `trash`) when they expire, and rewrite references to deleted files. Never delete a file still held by a running process, and require explicit user authorization before removing database recovery snapshots.

### Frontend Rules

- **Reuse existing UI components first (mandatory):** Before implementing or changing frontend UI, read `web/AGENTS.md` and the project `shadcn-ui` skill, search `web/src/components/` and the relevant feature for existing components, and read matching implementations and call sites. Do not start from custom markup or registry installation without checking the repository first.
- Prefer the project's shared business components over lower-level UI primitives when they cover the use case. Evaluate existing props, composition, and a compatible extension before introducing a replacement. Importing `Button` or `AlertDialog` does not satisfy this rule if the same behavior is already provided by a shared component such as `CopyButton` or `ConfirmDialog`.
- New implementations of common UI behavior require a concrete capability gap: identify the existing candidates and explain why reuse, composition, or a compatible extension is unsuitable in the change summary or PR description. Different text, dimensions, colors, or feature location alone do not justify duplication. Feature components may compose shared components with business data and actions. Follow the reuse workflow and component entry points in `web/AGENTS.md`; generic library or registry guidance does not override this project-specific priority.
- Use `bun` as the preferred package manager and script runner for the frontend (`web/`):
  - `bun install` for dependency installation
  - `bun run dev` for development server
  - `bun run build` for production build
  - `bun run i18n:*` for i18n tooling
- Frontend UI text must support i18n with `i18next`/`react-i18next`. Use flat JSON locale files in `web/src/i18n/locales/{lang}.json`, with English source strings as keys.
- In React components, use `useTranslation()` and call `t('English key')` for user-facing text.
- Follow `web/AGENTS.md` for detailed frontend conventions, including TypeScript, component structure, styling, accessibility, testing, and build checks.

### Design System Enforcement

The approved design system is the single source of truth for all UI implementation.
**Design-system specification set:** `docs/design-system/00-UTER-DESIGN-SYSTEM-OVERVIEW.md`, `docs/design-system/TOKEN-MANIFEST.json`, `docs/design-system/UDS-8.0.0-FINAL-IMPLEMENTATION-AND-ACCEPTANCE-REPORT.md`, and `docs/design-system/SHOWCASE-8.0.0.html`. UDS 8.0.0 (UTER DESIGN SYSTEM 8.0.0) is ACCEPTANCE_READY, not ACCEPTED; do not claim final acceptance. UDS 8.0.0 is the sole design system and authority.
**Visual specimen: `docs/design-system/SHOWCASE-8.0.0.html`** — open it to see every
font size, color, size tier, and component rendered with the real tokens.

Before changing any UI code, read the relevant chapters of the spec (§1 typography,
§2 colors, §10–§13 components, §15 focus/accessibility, §16 responsive,
§26 exceptions) and the implementation under
`web/src/design-system/`. If the documentation conflicts with the implementation,
do not silently choose one: design values come from code (`tokens/`, `theme.css`),
rules and boundaries come from the spec.

**Mandatory rules:**

- Use approved design tokens for colors, typography, spacing, radii, shadows, and
  motion. Do not introduce arbitrary colors, font sizes, spacing values, shadows,
  or border radii without authorization.
- Reuse existing `web/src/components/ui/` components before creating new ones.
  Do not duplicate existing component implementations to bypass design-system
  restrictions.
- Preserve existing design-system APIs and naming conventions.
- Follow the approved Web and H5 responsive rules: desktop and mobile share one
  type scale; H5 form input text defaults to at least 16px (iOS Safari
  auto-zoom guard, spec §1.7) while regular body text stays 14px.
- Implement all applicable interaction states, loading states, empty states, error
  states, and accessibility behavior.
- Do not change unrelated business logic while implementing UI changes.
- If a target effect must match another product (e.g. "same look as upstream"),
  encode that **effect** as a token or a spec clause and implement against it.
  Matching another codebase's class names is never a reason to register an
  exception or to bypass tokens. See spec §17.5 / §26.

**Before implementation:** inspect the relevant design rules and existing
components; identify reusable components and tokens; identify affected pages,
breakpoints, and interaction states; list any missing or contradictory design
rules instead of inventing new decisions.

**During implementation:** prefer existing components and approved variants;
extend the design system only when necessary and record the reason and scope;
never disable lint rules, weaken tests, or bypass CI to make a change pass; never
claim a test passed unless it was actually executed and its result verified.

**Required verification (report each result explicitly):**

```bash
cd web
bun run lint:design:strict                    # T1–T18 token gate
bunx vitest run src/design-system/__tests__   # guard tests
npx tsgo -b --force                           # frontend type gate
```

For visual changes, also open the specimen page and compare the affected
sections. Two screenshot-diff tracks exist, and **neither runs in CI**:

```bash
cd web
bun run test:visual        # track 1: SHOWCASE-8.0.0.html diff, zero-dep, headless Chrome
bun run test:visual:e2e    # track 2: Playwright diff of real routes, needs the full stack
```

- Track 1 (`scripts/visual-regression.mjs`) screenshots
  `docs/design-system/SHOWCASE-8.0.0.html` at 1440x900 and 390x844 and compares
  hashes stored in `visual-regression/baseline.json`.
- Track 2 (`web/e2e/visual/`) covers real routes, including authenticated ones,
  and requires the Go backend plus `bun run dev` to be running.
- Pixel baselines depend on local font rendering and GPU compositing, so both
  tracks are deliberately **local-only**; wiring them into CI would produce
  cross-OS flakes. Both exit non-zero with `BLOCKED` (track 1: exit 2; track 2
  via `lib/service-gate.ts`) when the browser or service stack is missing.
  `BLOCKED` means *not executed* — never report it as a pass.

**Completion criteria:** a UI task is complete only when the implementation follows
the approved rules, introduces no new token violations, required checks pass (or
remaining failures are documented with command, output, and reason), existing
functionality is intact, verification evidence is provided, and any design-system
exception is registered in the spec (§26; A-class scanning exceptions also go in
the gate's `ALLOWLIST`, B-class acceptance-scope exceptions like E28 do not).

Never report full compliance based solely on visual inspection or a successful
compilation.

### Project Governance

**Issues:** When opening a GitHub issue, first refuse out-of-scope requests listed in `.agents/github/ISSUE.md` (Coding Plan, reverse-engineered channels, third-party wrappers, Codex reverse-proxy compatibility, pass-through-only forwarding, third-party hosts). Tell the user and do not file. Then search <https://uter.ai/docs> , <https://deepwiki.com/uter-ai/uter> , the README, and the code. If this is a usage, configuration, or integration question, answer the user from that material and do not file. Otherwise fill `.agents/github/ISSUE.md` as the entire body. If actual behavior, impact, frequency, evidence that the problem is in uter, or the applicable relay/billing/frontend/deployment items are missing, ask the user those questions and wait. Do not invent them. Do not tell the user to confirm a template. Do not use GitHub issue forms.

**Pull Requests:** Disabled by the current local main-only governance policy. Agents MUST NOT create, update, review or merge Pull Requests. The repository templates remain historical reference material only and do not grant execution permission.



---

## 9. Git Submission and Artifact Hygiene (P0)

Before any `git add`, `git commit`, `git push`, GitHub API write, or automated sync, every AI agent MUST read and follow `.uap/security/GIT-SUBMISSION-AND-ARTIFACT-HYGIENE.md`.

- This policy is mandatory for all AI tools and all repository paths; it supplements (does not replace) the existing Change Protection rules.
- Never assume `.gitignore` protects already-tracked files. Inspect tracked files and the complete staged diff.
- Stage only explicit paths. Do not use `git add .`, `git add -A`, or `git add --all` as a default.
- Run secret scanning against both the working tree and staged diff; if the scanner is missing, incomplete, or fails, block commit/push and report NOT_VERIFIED.
- Never commit real credentials, private keys, production/user databases, logs, local state, caches, build outputs, or temporary AI-agent artefacts.
- Preserve UAP/UDS specifications, source code, tests, dependency lockfiles, CI workflows, curated evidence, and registered visual regression baselines; do not apply blanket ignore rules to source directories.
- A clean `.gitignore` result is not proof of safety. Review every staged path and content before committing.
- Do not bypass hooks, CI, secret scanners, or this policy using `--no-verify`, forced pushes, or modified ignore rules.
- If any file is ambiguous, stop and report it instead of guessing.
