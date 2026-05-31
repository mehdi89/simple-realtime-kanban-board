import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError } from '../api/client'
import { useApiClient } from '../context'
import { wsKeys } from '../keys'
import type { Label } from '../types'

/** All labels in a workspace. Disabled when there is no token. */
export function useLabels(wsId: string) {
  const api = useApiClient()
  return useQuery({
    queryKey: wsKeys(wsId).labels(),
    queryFn: () => api.listLabels(wsId),
    enabled: api.getToken() !== null,
  })
}

export function useCreateLabel(wsId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<{ label: Label }, ApiError, { name: string; color?: string }>({
    mutationFn: (input) => api.createLabel(wsId, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).labels() })
    },
  })
}

export function useDeleteLabel(wsId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<void, ApiError, { labelId: string }>({
    mutationFn: ({ labelId }) => api.deleteLabel(wsId, labelId),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).labels() })
    },
  })
}
