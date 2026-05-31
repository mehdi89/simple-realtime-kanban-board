// @kanban/core — headless logic. ZERO react-dom, ZERO localStorage (use
// StorageAdapter), ZERO process.env (config injected) (AGENTS.md §6).

// Types
export type {
  Role,
  User,
  Workspace,
  AuthResponse,
  MeResponse,
  SignupInput,
  LoginInput,
  Board,
  Column,
  Issue,
  Label,
  Comment,
  Member,
  BoardView,
  IssueDetail,
  Activity,
} from './types'

// Platform seams
export type { StorageAdapter, NavigationAdapter } from './adapters'

// API client
export { ApiClient, ApiError, TOKEN_KEY } from './api/client'

// Provider + context hooks
export { KanbanProvider, type KanbanProviderProps } from './provider'
export { useKanban, useApiClient, useNavigation } from './context'
export { createQueryClient } from './query-client'

// Query keys
export { authKeys, workspaceKeys, wsKeys } from './keys'

// Ordering
export { fractionalPosition, POSITION_STEP } from './position'

// Hooks
export { useMe, useLogin, useSignup, useLogout } from './auth/hooks'
export { useWorkspaces, useCreateWorkspace } from './workspace/hooks'
export { useMounted } from './hooks/useMounted'
export { useRealtime } from './realtime/useRealtime'
export {
  useBoards,
  useBoardView,
  useCreateBoard,
  useCreateColumn,
  useUpdateColumn,
} from './board/hooks'
export {
  useIssueDetail,
  useCreateIssue,
  useUpdateIssue,
  useMoveIssue,
  useAssignIssue,
  useDeleteIssue,
  useAddIssueLabel,
  useRemoveIssueLabel,
} from './issue/hooks'
export { useLabels, useCreateLabel, useDeleteLabel } from './label/hooks'
export { useCreateComment } from './comment/hooks'
export { useMembers } from './member/hooks'
export { useActivity } from './activity/hooks'

// Stores
export { useUiStore } from './store/ui'
export { usePresence, usePresenceStore } from './store/presence'
