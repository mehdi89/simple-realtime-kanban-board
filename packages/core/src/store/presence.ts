import { create } from 'zustand'

// Ephemeral presence (who is viewing each workspace), populated by WS presence
// messages. Ephemeral UI state -> Zustand, not TanStack Query (AGENTS.md §6).
interface PresenceState {
  byWorkspace: Record<string, string[]>
  setPresence: (wsId: string, userIds: string[]) => void
}

export const usePresenceStore = create<PresenceState>((set) => ({
  byWorkspace: {},
  setPresence: (wsId, userIds) =>
    set((s) => ({ byWorkspace: { ...s.byWorkspace, [wsId]: userIds } })),
}))

/** The user ids currently viewing the workspace. */
export function usePresence(wsId: string): string[] {
  return usePresenceStore((s) => s.byWorkspace[wsId] ?? [])
}
