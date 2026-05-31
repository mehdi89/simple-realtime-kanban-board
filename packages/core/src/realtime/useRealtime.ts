import { useEffect } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { useApiClient, useKanban } from '../context'

/**
 * Opens a WebSocket to the server scoped to one workspace and invalidates the
 * workspace's TanStack Query keys on every change message. WS events ONLY
 * invalidate Query — they never write into a store or the cache directly
 * (AGENTS.md §6). Auto-reconnects with a short backoff.
 */
export function useRealtime(wsId: string): void {
  const api = useApiClient()
  const { wsBaseUrl } = useKanban()
  const qc = useQueryClient()

  useEffect(() => {
    const token = api.getToken()
    if (!token || !wsId || typeof window === 'undefined') return

    const base =
      wsBaseUrl ||
      `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}`
    const url = `${base}/ws?access_token=${encodeURIComponent(token)}&workspace=${encodeURIComponent(wsId)}`

    let closed = false
    let socket: WebSocket | null = null
    let retry: ReturnType<typeof setTimeout> | null = null

    const connect = () => {
      if (closed) return
      socket = new WebSocket(url)
      socket.onmessage = () => {
        // Any change in this workspace -> refetch its data. The key prefix
        // ['ws', wsId] covers boards, board views, issues, labels, members.
        void qc.invalidateQueries({ queryKey: ['ws', wsId] })
      }
      socket.onclose = () => {
        if (!closed) retry = setTimeout(connect, 2000)
      }
      socket.onerror = () => socket?.close()
    }
    connect()

    return () => {
      closed = true
      if (retry) clearTimeout(retry)
      socket?.close()
    }
  }, [api, wsBaseUrl, wsId, qc])
}
