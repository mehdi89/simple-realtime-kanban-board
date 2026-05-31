import { create } from 'zustand'

// Ephemeral UI state only (AGENTS.md §6). Server-derived data lives in TanStack
// Query, never here. WebSocket events (Phase 4) invalidate Query — they NEVER
// write into this store.
interface UiState {
  activeWorkspaceId: string | null
  setActiveWorkspace: (id: string | null) => void
}

export const useUiStore = create<UiState>((set) => ({
  activeWorkspaceId: null,
  setActiveWorkspace: (id) => set({ activeWorkspaceId: id }),
}))
