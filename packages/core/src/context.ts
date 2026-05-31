import { createContext, useContext } from 'react'
import type { ApiClient } from './api/client'
import type { NavigationAdapter } from './adapters'

export interface KanbanContextValue {
  api: ApiClient
  navigation: NavigationAdapter
  /** WebSocket origin (e.g. wss://host). Empty => derive from window.location. */
  wsBaseUrl: string
}

export const KanbanContext = createContext<KanbanContextValue | null>(null)

export function useKanban(): KanbanContextValue {
  const value = useContext(KanbanContext)
  if (!value) {
    throw new Error('useKanban must be used within <KanbanProvider>')
  }
  return value
}

export function useApiClient(): ApiClient {
  return useKanban().api
}

export function useNavigation(): NavigationAdapter {
  return useKanban().navigation
}
