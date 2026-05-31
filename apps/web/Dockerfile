# Build the Next.js standalone server. Context is the repo root.
FROM node:24-alpine AS build
RUN corepack enable && corepack prepare pnpm@10.33.1 --activate
WORKDIR /app

# Install deps with the lockfile (copy manifests first for layer caching).
COPY pnpm-workspace.yaml pnpm-lock.yaml package.json turbo.json tsconfig.base.json ./
COPY apps/web/package.json ./apps/web/
COPY packages/core/package.json ./packages/core/
COPY packages/ui/package.json ./packages/ui/
COPY packages/views/package.json ./packages/views/
RUN pnpm install --frozen-lockfile

# Copy the rest and build. NEXT_PUBLIC_* are inlined at build time; empty base
# URL => same-origin requests (the proxy routes /api and /ws to the server).
COPY . .
ARG NEXT_PUBLIC_API_URL=""
ARG NEXT_PUBLIC_WS_URL=""
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL \
    NEXT_PUBLIC_WS_URL=$NEXT_PUBLIC_WS_URL \
    NEXT_TELEMETRY_DISABLED=1
RUN pnpm --filter web build

FROM node:24-alpine AS run
WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3001 \
    HOSTNAME=0.0.0.0
RUN adduser -D -u 10001 app
# Standalone output preserves the monorepo layout under apps/web.
COPY --from=build --chown=app:app /app/apps/web/.next/standalone ./
COPY --from=build --chown=app:app /app/apps/web/.next/static ./apps/web/.next/static
COPY --from=build --chown=app:app /app/apps/web/public ./apps/web/public
USER app
EXPOSE 3001
CMD ["node", "apps/web/server.js"]
