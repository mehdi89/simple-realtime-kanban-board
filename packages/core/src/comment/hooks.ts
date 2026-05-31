import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiError } from '../api/client'
import { useApiClient } from '../context'
import { wsKeys } from '../keys'
import type { Comment } from '../types'

export function useCreateComment(wsId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<{ comment: Comment }, ApiError, { issueId: string; content: string }>({
    mutationFn: ({ issueId, content }) => api.createComment(wsId, issueId, { content }),
    onSuccess: (_data, { issueId }) => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).issue(issueId) })
    },
  })
}
