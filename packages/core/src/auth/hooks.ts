import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError } from '../api/client'
import { useApiClient, useNavigation } from '../context'
import { authKeys } from '../keys'
import type { AuthResponse, LoginInput, MeResponse, SignupInput } from '../types'

/** Current session (user + workspaces). Disabled when there is no token. */
export function useMe() {
  const api = useApiClient()
  return useQuery<MeResponse>({
    queryKey: authKeys.me(),
    queryFn: () => api.me(),
    enabled: api.getToken() !== null,
    retry: false,
  })
}

function seedSession(
  qc: ReturnType<typeof useQueryClient>,
  api: ReturnType<typeof useApiClient>,
  data: AuthResponse,
) {
  api.setToken(data.token)
  qc.setQueryData<MeResponse>(authKeys.me(), { user: data.user, workspaces: data.workspaces })
}

export function useLogin() {
  const api = useApiClient()
  const qc = useQueryClient()
  const nav = useNavigation()
  return useMutation<AuthResponse, ApiError, LoginInput>({
    mutationFn: (input) => api.login(input),
    onSuccess: (data) => {
      seedSession(qc, api, data)
      nav.replace('/dashboard')
    },
  })
}

export function useSignup() {
  const api = useApiClient()
  const qc = useQueryClient()
  const nav = useNavigation()
  return useMutation<AuthResponse, ApiError, SignupInput>({
    mutationFn: (input) => api.signup(input),
    onSuccess: (data) => {
      seedSession(qc, api, data)
      nav.replace('/dashboard')
    },
  })
}

/** Returns a logout callback: clears token + cache and navigates to /login. */
export function useLogout() {
  const api = useApiClient()
  const qc = useQueryClient()
  const nav = useNavigation()
  return () => {
    api.clearToken()
    qc.clear()
    nav.replace('/login')
  }
}
