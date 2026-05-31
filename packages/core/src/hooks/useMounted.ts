import { useEffect, useState } from 'react'

/**
 * True only after the first client mount. Gate token/localStorage-dependent UI
 * on this so the server render and the first client render agree — otherwise
 * `api.getToken()` returns null on the server but a token on the client, causing
 * a React hydration mismatch.
 */
export function useMounted(): boolean {
  const [mounted, setMounted] = useState(false)
  useEffect(() => setMounted(true), [])
  return mounted
}
