import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError } from '../api/client'
import { useApiClient } from '../context'
import { wsKeys } from '../keys'
import type { BoardView, Issue, IssueDetail } from '../types'

/** Full issue detail (issue + labels + comments). Disabled without a token. */
export function useIssueDetail(wsId: string, issueId: string) {
  const api = useApiClient()
  return useQuery<IssueDetail>({
    queryKey: wsKeys(wsId).issue(issueId),
    queryFn: () => api.getIssueDetail(wsId, issueId),
    enabled: api.getToken() !== null,
  })
}

export function useCreateIssue(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<
    { issue: Issue },
    ApiError,
    { columnId: string; title: string; content?: string }
  >({
    mutationFn: ({ columnId, ...input }) => api.createIssue(wsId, columnId, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
    },
  })
}

export function useUpdateIssue(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<
    { issue: Issue },
    ApiError,
    { issueId: string; title?: string; content?: string }
  >({
    mutationFn: ({ issueId, ...input }) => api.updateIssue(wsId, issueId, input),
    onSuccess: (_data, { issueId }) => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).issue(issueId) })
    },
  })
}

// useMoveIssue optimistically relocates the issue in the cached board view so a
// drag feels instant, and rolls back on error. Fractional positions mean the
// server move is a single-row update (AGENTS.md §5).
export function useMoveIssue(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<
    { issue: Issue },
    ApiError,
    { issueId: string; columnId: string; position: number },
    { previous: BoardView | undefined }
  >({
    mutationFn: ({ issueId, ...input }) => api.moveIssue(wsId, issueId, input),
    onMutate: async ({ issueId, columnId, position }) => {
      const key = wsKeys(wsId).boardView(boardId)
      await qc.cancelQueries({ queryKey: key })
      const previous = qc.getQueryData<BoardView>(key)
      if (previous) {
        qc.setQueryData<BoardView>(key, {
          ...previous,
          issues: previous.issues.map((i) =>
            i.id === issueId ? { ...i, columnId, position } : i,
          ),
        })
      }
      return { previous }
    },
    onError: (_err, _vars, ctx) => {
      if (ctx?.previous) qc.setQueryData(wsKeys(wsId).boardView(boardId), ctx.previous)
    },
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
    },
  })
}

export function useAssignIssue(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<
    { issue: Issue },
    ApiError,
    { issueId: string; memberId: string | null }
  >({
    mutationFn: ({ issueId, memberId }) => api.assignIssue(wsId, issueId, { memberId }),
    onSuccess: (_data, { issueId }) => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).issue(issueId) })
    },
  })
}

export function useDeleteIssue(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<void, ApiError, { issueId: string }>({
    mutationFn: ({ issueId }) => api.deleteIssue(wsId, issueId),
    onSuccess: (_data, { issueId }) => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).issue(issueId) })
    },
  })
}

export function useAddIssueLabel(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<void, ApiError, { issueId: string; labelId: string }>({
    mutationFn: ({ issueId, labelId }) => api.addIssueLabel(wsId, issueId, labelId),
    onSuccess: (_data, { issueId }) => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).issue(issueId) })
    },
  })
}

export function useRemoveIssueLabel(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<void, ApiError, { issueId: string; labelId: string }>({
    mutationFn: ({ issueId, labelId }) => api.removeIssueLabel(wsId, issueId, labelId),
    onSuccess: (_data, { issueId }) => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).issue(issueId) })
    },
  })
}
