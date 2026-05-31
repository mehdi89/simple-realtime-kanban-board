import { useQuery } from '@tanstack/react-query'
import { useApiClient } from '../context'
import { wsKeys } from '../keys'

/** Recent workspace activity (derived audit rows). Disabled without a token. */
export function useActivity(wsId: string, limit = 50) {
  const api = useApiClient()
  return useQuery({
    queryKey: wsKeys(wsId).activity(),
    queryFn: () => api.listActivity(wsId, limit),
    enabled: api.getToken() !== null,
  })
}
