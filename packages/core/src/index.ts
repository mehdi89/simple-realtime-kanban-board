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

// Hooks
export { useMe, useLogin, useSignup, useLogout } from './auth/hooks'
export { useWorkspaces, useCreateWorkspace } from './workspace/hooks'
export { useMounted } from './hooks/useMounted'

// Stores
export { useUiStore } from './store/ui'
