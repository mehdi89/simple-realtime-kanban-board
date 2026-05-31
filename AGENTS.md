# AGENTS.md — Kanban Engineering Bible

> Single source of architectural truth. Every rule here is **load-bearing**. When a
> rule exists, it is because violating it caused (or would obviously cause) a real bug.
> When you fix a bug rooted in a violation, add the rule here with a one-line rationale.
>
> `CLAUDE.md` is a symlink to this file. Same content for every agent and IDE.

This project mirrors the architecture of `multica-ai/multica`, scoped to a real-time
multi-user kanban core. Agents are **out of scope for v1** but the schema and code leave
clean seams for them (see §Polymorphic actors).

---

## 0. Canonical decisions (do not diverge)

| Thing | Value |
|-------|-------|
| Node package scope | `@kanban/*` (`@kanban/core`, `@kanban/ui`, `@kanban/views`) |
| Web app package | `web` (in `apps/web`) |
| Go module path | `github.com/kanban/server` (module root = `server/`) |
| Go API port (dev) | `8088` (env `PORT`) |
| Web port (dev) | `3001` (env `WEB_PORT`) |
| Postgres host port (dev) | `5544` (env `PGPORT`) → container `5432` |
| Postgres version | 17 (with `pgvector` extension installed but **unused** in v1) |
| DB connection | env `DATABASE_URL` |
| JWT | HS256, env `JWT_SECRET`, alg pinned, lifetime `JWT_TTL` |
| WS endpoint | `/ws` (JWT-authed, origin-checked against `ALLOWED_ORIGINS`) |

Ports are env-overridable so parallel git worktrees can run against one Postgres
(unique DB name + ports per worktree). See `Makefile`.

---

## 1. Repository layout

```
apps/web/            Next.js 16 App Router — the ONLY place Next.js APIs appear.
packages/core/       Headless logic: zustand stores, react-query hooks, api client,
                     StorageAdapter + NavigationAdapter interfaces.
packages/ui/         Atomic primitives (shadcn / Base UI). No business logic.
packages/views/      Business components/pages, one per route (BoardPage, IssuePage…).
server/cmd/server/   HTTP/WS API entry (main.go, router.go).
server/cmd/migrate/  Migration runner.
server/internal/     handler / service / realtime / events / auth / middleware.
server/pkg/db/       queries/ (sqlc input .sql) + generated/ (sqlc output, do not edit).
server/migrations/   Numbered, append-only SQL.
e2e/                 Playwright against full docker-compose.
```

---

## 2. Server layering (strict, one-directional)

```
handler (Chi)  →  HTTP/WS adapters; NEVER touch the DB directly.
   ↓
service        →  business logic; owns transactions; calls multiple queries; emits events.
   ↓
queries (sqlc) →  typed SQL only.
```

- **RULE (DI):** Constructor-based dependency injection everywhere. No package-level
  globals, no `init()` side effects. Wiring happens in `cmd/server/main.go`.
  Example: `issueSvc := service.NewIssueService(queries, pool)`; the hub/bus are
  wired at the router/middleware boundary (see §3 emission point).
  Rationale: globals make handlers untestable and create import cycles.
- **RULE (no DB in handlers):** A handler may call services only. If a handler imports
  `pgx` or `generated`, that's a bug.
- **RULE (transactions in service):** Multi-statement consistency (e.g. create issue +
  write activity) is wrapped in a `pgx` transaction inside the service, never split
  across handler calls.

---

## 3. Events & realtime ordering

In-process synchronous event bus (`internal/events`). Something emits; listeners react.

- **RULE (listener order is load-bearing):** **Subscriber listeners MUST register before
  notification/broadcaster listeners.** Subscribers write derived state (activity rows);
  notification listeners assume that derived state already exists. Registration order is
  documented in `cmd/server/main.go` with this rule cited. Reordering = silent data bug.
- Flow: `mutation succeeds → event on bus → broadcaster listener pushes a typed message to
  the Hub → Hub fans out to clients in that workspace → client invalidates Query`.
- **Emission point (v1):** a `PublishMutations` middleware on the workspace routes emits one
  workspace-scoped event after each successful (2xx) mutation, instead of every service
  method emitting. Same bus, same listeners, far less coupling; events carry the
  resource/action + any board/issue id from the route. Realtime invalidation is
  workspace-scoped (`['ws', wsId]`) regardless. Move emission into services if/when an
  event needs richer per-entity payload (e.g. a detailed activity feed).

---

## 4. Realtime transport

- One endpoint: `GET /ws`. Authed by JWT (query param / `Sec-WebSocket-Protocol` /
  cookie). **Origin checked** against `ALLOWED_ORIGINS`. Reject otherwise.
- `Hub` holds connections grouped by `workspace_id`. Fan-out is workspace-scoped.
- **RULE (Redis optional):** Without `REDIS_URL`, use the in-process hub (single node).
  `REALTIME_RELAY_MODE` (`legacy`/`dual`/`sharded`) gates the Redis stream relay for safe
  multi-node rollout. **Single-node self-host MUST work with just Postgres.**

---

## 5. Data model & multi-tenancy

- **RULE (workspace scoping):** EVERY query filters by `workspace_id`. No exceptions.
  A query without a `workspace_id` predicate is a cross-tenant leak. The only tables
  exempt are `user` (global identity) and the `workspace`/`member` lookup itself.
- **RULE (polymorphic actors):** Every actor field is `(*_type, *_id)` —
  `assignee_type/assignee_id`, `creator_type/creator_id`, `author_type/author_id`.
  `*_type` is a `TEXT CHECK (… IN ('member','agent'))`. **Only `'member'` is used in v1;
  `'agent'` is reserved.** Rationale: retrofitting polymorphic actors after launch is
  the single most painful migration; we pay the small cost now.
- **RULE (append-only migrations):** Migrations are numbered (`0001_…sql`) and never
  edited once applied. Schema changes are new files only.
- **RULE (fractional position):** Ordering columns (`board.position`, `column.position`,
  `issue.position`) use a fractional/lexical scheme so a drag-reorder is a **single-row
  update**, never a full reindex.

---

## 6. Frontend state discipline (hard rules)

- **RULE (Query for server state):** TanStack Query owns ALL server-derived state.
  Zustand is ONLY for ephemeral UI state (selection, modals, drafts, drag state, presence).
- **RULE (WS invalidates, never writes):** WebSocket events **invalidate** TanStack Query
  keys. They NEVER write directly into Zustand or the Query cache. This is the rule that
  keeps the cache from corrupting under concurrent edits.
- **RULE (wsId in every key):** Every workspace-scoped Query key includes `wsId` as a
  prefix segment, e.g. `['ws', wsId, 'boards']`. Switching workspace then auto-invalidates.
- **Package purity (enforced in CI / lint):**
  - `packages/core/` — ZERO `react-dom`, ZERO `localStorage` (use `StorageAdapter`),
    ZERO `process.env` (config injected by the app).
  - `packages/views/` — ZERO `next/*`, ZERO `react-router-dom`; navigate via
    `NavigationAdapter`; read data via `@kanban/core` hooks, never direct store imports.
  - `packages/ui/` — ZERO `@kanban/core` imports, ZERO business logic.
- **RULE (no duplication):** If the same logic would live in two apps, extract it to a
  shared package. Packages export raw `.ts`/`.tsx`; the app's bundler compiles them
  directly — no build step between packages, instant HMR.

---

## 7. Trust boundaries

- **RULE (typed UUID parsing):** At every input boundary, parse UUIDs with
  `parseUUIDOrBadRequest` (returns 400 on malformed input). For values already trusted
  (from the DB), use the strict parser that panics → caught by `chi.Recoverer` → 500.
  NEVER a generic helper that hides a parse failure behind a zero value.
- **RULE (Recoverer):** `chi.Recoverer` is mounted so panics are logged + 500'd, not fatal.

---

## 8. Version discipline

- All JS/TS dependency versions live in the `catalog:` of `pnpm-workspace.yaml`. Packages
  reference `"catalog:"`, never a literal version. Bump in one place.
- Go versions are pinned in `server/go.mod`. Toolchain: Go 1.26.

---

## 9. Pre-PR checklist (verify before every PR)

- [ ] Every server query filters by `workspace_id`.
- [ ] Every TanStack Query key includes `wsId`.
- [ ] `packages/core/` has zero react-dom, zero localStorage, zero process.env.
- [ ] `packages/views/` has zero `next/*`, zero react-router-dom.
- [ ] `packages/ui/` has zero `@kanban/core` imports.
- [ ] Event listener registration order: subscribers before notifications.
- [ ] WS events invalidate Query; never write directly to stores.
- [ ] Migrations are append-only.
- [ ] No globals, no `init()`; all wiring via constructors.

---

## 10. Build phases (each shippable; do not skip ahead)

1. **Skeleton** — monorepo, pnpm+turbo, Postgres, first migration (user/workspace/member),
   email+password → JWT, health endpoint, Chi router, slog. *Done: `make dev` → sign up,
   see your workspace.*
2. **Boards & Cards CRUD** — board/column/issue/label/issue_label/comment migrations
   (polymorphic actors), sqlc queries, handler→service→repo, Linear-shaped UI.
3. **Drag & Drop + Ordering** — @dnd-kit, fractional position, optimistic Query updates.
4. **Real-Time WebSocket** — `/ws`, events.Bus, broadcaster listeners, Query invalidation.
5. **Polish** — activity feed, presence, typed UUID parsers, error/empty states.
6. **Packaging & Self-Host** — Dockerfiles, selfhost compose, auth gating, CI w/ real PG.

Later (optional): agent layer via `Backend` interface — enabled for free by §5 polymorphic
actors.

---

## 11. Environment & hard-won gotchas

- **RULE (standalone git repo):** This project MUST be its own git repository. It lives at
  `kanban-app/` inside an ops repo (`/home/fingerprint/dev-server`) whose `.gitignore`
  contains `*` (ignore everything). **Bug:** Tailwind v4's oxide scanner honors `.gitignore`
  up to the git root; with the ops repo as root, every source file was ignored, so
  Tailwind generated preflight + theme but **zero utilities** — the app rendered totally
  unstyled. Running `git init` in `kanban-app/` makes the sane local `.gitignore` govern and
  the scanner recurses correctly. Symptom to recognize: only root-level `@source` files get
  classes; everything in a subdirectory is silently skipped.
- **Tailwind v4 + monorepo `@source`:** the app is auto-detected; sibling packages
  (`packages/ui`, `packages/views`) live outside `apps/web` and must be listed with
  `@source` in `apps/web/src/app/globals.css`. Bundler (Turbopack vs webpack) is NOT the
  issue — gitignore is. Turbopack is the default and works.
- **Toolchain (this dev box):** Go 1.26.3 at `/usr/local/go` (on PATH via `~/.profile`),
  sqlc at `~/go/bin/sqlc`. Node 24 / pnpm 10.33 already present.
- **Dev ports (env-overridable):** API `8088`, web `3001`, Postgres host `5544`. Chosen to
  avoid the many other services already running on this shared box (3000, 8000-8002, 5432…).
- **`make dev` model:** Postgres in Docker (`docker-compose.yml`); Go server + Next.js on
  the host. `.env` (from `.env.example`) is loaded by the Makefile and exported to all
  recipes.
