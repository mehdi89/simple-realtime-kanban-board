'use client'

import type { ReactNode } from 'react'
import { useRouter } from 'next/navigation'
import {
  KanbanProvider,
  type NavigationAdapter,
  type StorageAdapter,
} from '@kanban/core'
import { ReactQueryDevtools } from '@tanstack/react-query-devtools'

// localStorage-backed StorageAdapter. apps/web is the ONLY place localStorage
// and process.env are allowed (AGENTS.md §6). SSR-guarded.
const storage: StorageAdapter = {
  get: (k) => (typeof window === 'undefined' ? null : window.localStorage.getItem(k)),
  set: (k, v) => {
    if (typeof window !== 'undefined') window.localStorage.setItem(k, v)
  },
  remove: (k) => {
    if (typeof window !== 'undefined') window.localStorage.removeItem(k)
  },
}

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8088'
// Empty => useRealtime derives wss://<current-host> (same-origin prod via proxy).
const WS_BASE_URL = process.env.NEXT_PUBLIC_WS_URL ?? ''

export function Providers({ children }: { children: ReactNode }) {
  const router = useRouter()
  // Recreated each render; KanbanProvider wraps it in a stable ref internally.
  const navigation: NavigationAdapter = {
    push: (p) => router.push(p),
    replace: (p) => router.replace(p),
  }

  return (
    <KanbanProvider
      apiBaseUrl={API_BASE_URL}
      wsBaseUrl={WS_BASE_URL}
      storage={storage}
      navigation={navigation}
    >
      {children}
      <ReactQueryDevtools initialIsOpen={false} />
    </KanbanProvider>
  )
}
