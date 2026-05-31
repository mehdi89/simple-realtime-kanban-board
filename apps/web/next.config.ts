import type { NextConfig } from 'next'

const nextConfig: NextConfig = {
  reactStrictMode: true,
  // Compile the workspace packages directly from source — no build step between
  // packages, instant HMR (AGENTS.md §6).
  transpilePackages: ['@kanban/core', '@kanban/ui', '@kanban/views'],
}

export default nextConfig
