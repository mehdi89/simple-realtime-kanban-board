import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError } from '../api/client'
import { useApiClient } from '../context'
import { wsKeys } from '../keys'
import type { Board, BoardView, Column } from '../types'

/** All boards in a workspace. Disabled when there is no token. */
export function useBoards(wsId: string) {
  const api = useApiClient()
  return useQuery({
    queryKey: wsKeys(wsId).boards(),
    queryFn: () => api.listBoards(wsId),
    enabled: api.getToken() !== null,
  })
}

/** Full board view (board + columns + issues + issueLabels). */
export function useBoardView(wsId: string, boardId: string) {
  const api = useApiClient()
  return useQuery<BoardView>({
    queryKey: wsKeys(wsId).boardView(boardId),
    queryFn: () => api.boardView(wsId, boardId),
    enabled: api.getToken() !== null,
  })
}

export function useCreateBoard(wsId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<{ board: Board }, ApiError, { name: string }>({
    mutationFn: (input) => api.createBoard(wsId, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boards() })
    },
  })
}

export function useCreateColumn(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<{ column: Column }, ApiError, { name: string }>({
    mutationFn: (input) => api.createColumn(wsId, boardId, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
    },
  })
}

export function useUpdateColumn(wsId: string, boardId: string) {
  const api = useApiClient()
  const qc = useQueryClient()
  return useMutation<
    { column: Column },
    ApiError,
    { columnId: string; name?: string; position?: number }
  >({
    mutationFn: ({ columnId, ...input }) => api.updateColumn(wsId, columnId, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: wsKeys(wsId).boardView(boardId) })
    },
  })
}
