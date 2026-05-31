// Query-key factories. RULE (AGENTS.md §6): every workspace-scoped key starts
// with ['ws', wsId, …] so switching workspace auto-invalidates the cache.

export const authKeys = {
  me: () => ['auth', 'me'] as const,
}

export const workspaceKeys = {
  all: () => ['workspaces'] as const,
}

/** Workspace-scoped key factory — used from Phase 2 onward (boards, issues…). */
export const wsKeys = (wsId: string) => ({
  root: () => ['ws', wsId] as const,
  boards: () => ['ws', wsId, 'boards'] as const,
  board: (boardId: string) => ['ws', wsId, 'boards', boardId] as const,
  boardView: (boardId: string) => ['ws', wsId, 'boards', boardId, 'view'] as const,
  issue: (issueId: string) => ['ws', wsId, 'issues', issueId] as const,
  labels: () => ['ws', wsId, 'labels'] as const,
  members: () => ['ws', wsId, 'members'] as const,
  activity: () => ['ws', wsId, 'activity'] as const,
})
