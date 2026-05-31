# Kanban — real-time, multi-user kanban

A self-hostable, real-time multi-user kanban board (boards → columns → cards),
mirroring the architecture of [`multica-ai/multica`](https://github.com/multica-ai/multica)
scoped to the kanban core.

- **Backend:** Go 1.26, [chi](https://github.com/go-chi/chi), [pgx](https://github.com/jackc/pgx) + [sqlc](https://sqlc.dev) (no ORM), gorilla/websocket, JWT.
- **Frontend:** React 19, Next.js 16 (App Router), Tailwind v4, TanStack Query 5, Zustand 5, `@dnd-kit`.
- **Tooling:** pnpm workspaces + Turborepo, PostgreSQL 17 (+ pgvector), Docker Compose.

The engineering bible — every architectural rule with the reason behind it — is
[`AGENTS.md`](./AGENTS.md) (`CLAUDE.md` symlinks to it). Read it first.

## Layout

```
apps/web/          Next.js 16 App Router (the only place next/* appears)
packages/core/     Headless logic: api client, TanStack Query hooks, zustand, adapters
packages/ui/       Atomic primitives (shadcn-style) — no business logic
packages/views/    Business pages (BoardView, IssueModal, …) — no next/*
server/            Go API: handler -> service -> sqlc, migrations, realtime hub
```

## Develop

Requires Go 1.26, Node 22+, pnpm 10.28+, Docker. Then:

```bash
make dev      # Postgres (Docker) + Go API (:8088) + Next.js (:3001)
```

`make dev` copies `.env` from `.env.example`, brings up Postgres, applies
migrations, and runs both servers. Other targets: `make migrate`, `make sqlc`,
`make test`, `make typecheck`, `make build`.

## Self-host

Postgres + API + web + a Caddy reverse proxy, single origin, no Redis needed:

```bash
JWT_SECRET=$(openssl rand -hex 32) \
  docker compose -f docker-compose.selfhost.yml up -d --build
# open http://localhost:8080
```

Auth gating env: `ALLOW_SIGNUP`, `ALLOWED_EMAILS`, `ALLOWED_EMAIL_DOMAINS`.

## Build phases

Skeleton/auth → boards & cards CRUD → drag & drop → real-time WebSocket →
polish → packaging. See `AGENTS.md §10`.
