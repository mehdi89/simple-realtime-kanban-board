import { useQuery } from '@tanstack/react-query'
import { useApiClient } from '../context'
import { wsKeys } from '../keys'

/** All members of a workspace. Disabled when there is no token. */
export function useMembers(wsId: string) {
  const api = useApiClient()
  return useQuery({
    queryKey: wsKeys(wsId).members(),
    queryFn: () => api.listMembers(wsId),
    enabled: api.getToken() !== null,
  })
}
