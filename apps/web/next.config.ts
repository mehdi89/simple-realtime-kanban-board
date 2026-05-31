import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { NextConfig } from 'next'

// Monorepo root, so output file tracing bundles the workspace packages.
const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), '../..')

const nextConfig: NextConfig = {
  reactStrictMode: true,
  // Minimal self-contained server for the Docker runtime image.
  output: 'standalone',
  outputFileTracingRoot: repoRoot,
  // Compile the workspace packages directly from source — no build step between
  // packages, instant HMR (AGENTS.md §6).
  transpilePackages: ['@kanban/core', '@kanban/ui', '@kanban/views'],
}

export default nextConfig
