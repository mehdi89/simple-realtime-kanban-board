'use client'

import { useEffect } from 'react'
import { useApiClient, useNavigation } from '@kanban/core'
import { Spinner } from '@kanban/ui'

export default function Home() {
  const api = useApiClient()
  const nav = useNavigation()

  useEffect(() => {
    nav.replace(api.getToken() ? '/dashboard' : '/login')
  }, [api, nav])

  return (
    <div className="flex min-h-dvh items-center justify-center">
      <Spinner className="h-6 w-6" />
    </div>
  )
}
