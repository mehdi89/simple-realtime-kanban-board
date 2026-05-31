import { type FormEvent, useEffect, useState } from 'react'
import {
  ApiError,
  useCreateWorkspace,
  useLogout,
  useMe,
  useMounted,
  useNavigation,
} from '@kanban/core'
import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Input,
  Spinner,
} from '@kanban/ui'

export function DashboardView() {
  const mounted = useMounted()
  const { data, isLoading, isError } = useMe()
  const nav = useNavigation()
  const logout = useLogout()
  const createWorkspace = useCreateWorkspace()
  const [newName, setNewName] = useState('')

  // Auth guard: once mounted and the session query settles with no user, go to
  // /login. Gated on `mounted` so it can read the client-side token first.
  useEffect(() => {
    if (mounted && !isLoading && (isError || !data)) nav.replace('/login')
  }, [mounted, isLoading, isError, data, nav])

  // Render a consistent spinner on the server and the first client render
  // (before `mounted`) to avoid a hydration mismatch from the token-gated query.
  if (!mounted || isLoading) {
    return (
      <div className="flex min-h-dvh items-center justify-center">
        <Spinner className="h-6 w-6" />
      </div>
    )
  }
  if (!data) return null

  function onCreate(e: FormEvent) {
    e.preventDefault()
    const name = newName.trim()
    if (!name) return
    createWorkspace.mutate({ name }, { onSuccess: () => setNewName('') })
  }

  const createError =
    createWorkspace.error instanceof ApiError ? createWorkspace.error.message : null

  return (
    <div className="mx-auto min-h-dvh max-w-3xl px-4 py-10">
      <header className="mb-8 flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">
            Welcome, {data.user.name || data.user.email}
          </h1>
          <p className="text-sm text-muted-foreground">{data.user.email}</p>
        </div>
        <Button variant="outline" size="sm" onClick={logout}>
          Sign out
        </Button>
      </header>

      <section className="mb-8">
        <h2 className="mb-3 text-sm font-medium uppercase tracking-wide text-muted-foreground">
          Your workspaces
        </h2>
        <div className="grid gap-3 sm:grid-cols-2">
          {data.workspaces.map((ws) => (
            <Card
              key={ws.id}
              className="cursor-pointer transition-colors hover:bg-muted/40"
              onClick={() => nav.push('/w/' + ws.id)}
            >
              <CardHeader className="pb-2">
                <CardTitle className="text-base">{ws.name}</CardTitle>
              </CardHeader>
              <CardContent className="flex items-center justify-between pt-0">
                <span className="text-xs text-muted-foreground">/{ws.slug}</span>
                <span className="rounded-full bg-secondary px-2 py-0.5 text-xs font-medium text-secondary-foreground">
                  {ws.role}
                </span>
              </CardContent>
            </Card>
          ))}
        </div>
      </section>

      <section>
        <h2 className="mb-3 text-sm font-medium uppercase tracking-wide text-muted-foreground">
          Create a workspace
        </h2>
        <form className="flex gap-2" onSubmit={onCreate}>
          <Input
            placeholder="Workspace name"
            value={newName}
            onChange={(e) => setNewName(e.target.value)}
          />
          <Button type="submit" disabled={createWorkspace.isPending || !newName.trim()}>
            {createWorkspace.isPending ? <Spinner /> : 'Create'}
          </Button>
        </form>
        {createError ? <p className="mt-2 text-sm text-destructive">{createError}</p> : null}
      </section>
    </div>
  )
}
