import { type ReactNode, useMemo, useRef, useState } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ApiClient } from './api/client'
import type { NavigationAdapter, StorageAdapter } from './adapters'
import { KanbanContext } from './context'
import { createQueryClient } from './query-client'

export interface KanbanProviderProps {
  apiBaseUrl: string
  /** WebSocket origin (e.g. wss://host). Empty => derive from window.location. */
  wsBaseUrl?: string
  storage: StorageAdapter
  navigation: NavigationAdapter
  /** Optional override; one is created if omitted. */
  queryClient?: QueryClient
  children: ReactNode
}

/**
 * Root provider: builds the ApiClient + QueryClient and exposes them via
 * context. The host (apps/web) injects the StorageAdapter and NavigationAdapter,
 * keeping core free of localStorage and any router (AGENTS.md §6).
 */
export function KanbanProvider({
  apiBaseUrl,
  wsBaseUrl = '',
  storage,
  navigation,
  queryClient,
  children,
}: KanbanProviderProps) {
  const [client] = useState(() => queryClient ?? createQueryClient())
  const [api] = useState(() => new ApiClient(apiBaseUrl, storage))

  // The host may pass a new NavigationAdapter each render (e.g. a Next router
  // hook). Keep a stable wrapper that always calls the latest one, so the
  // context value never churns.
  const navRef = useRef(navigation)
  navRef.current = navigation
  const [stableNav] = useState<NavigationAdapter>(() => ({
    push: (p) => navRef.current.push(p),
    replace: (p) => navRef.current.replace(p),
  }))

  const value = useMemo(
    () => ({ api, navigation: stableNav, wsBaseUrl }),
    [api, stableNav, wsBaseUrl],
  )

  return (
    <QueryClientProvider client={client}>
      <KanbanContext.Provider value={value}>{children}</KanbanContext.Provider>
    </QueryClientProvider>
  )
}
