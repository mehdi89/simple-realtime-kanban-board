import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError } from '../api/client'
import { useApiClient } from '../context'
import { authKeys, workspaceKeys } from '../keys'
import type { Workspace } from '../types'

/** Dedicated workspace list (the dashboard reads workspaces off useMe instead). */
export function useWorkspaces() {
  const api = useApiClient()
  return useQuery({
    queryKey: workspaceKeys.all(),
    queryFn: () => api.listWorkspaces(),
    enabled: api.getToken() !== null,
  })
}

export function useCreateWorkspace() {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<{ workspace: Workspace }, ApiError, { name: string }>({
    mutationFn: (input) => api.createWorkspace(input),
    onSuccess: () => {
      // The session (useMe) carries the workspace list; refresh both sources.
      void qc.invalidateQueries({ queryKey: authKeys.me() })
      void qc.invalidateQueries({ queryKey: workspaceKeys.all() })
    },
  })
}
