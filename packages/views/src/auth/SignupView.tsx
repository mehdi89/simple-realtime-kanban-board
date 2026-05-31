import { type FormEvent, useState } from 'react'
import { ApiError, useNavigation, useSignup } from '@kanban/core'
import { Button, Input, Label, Spinner } from '@kanban/ui'
import { AuthShell } from './auth-shell'

export function SignupView() {
  const signup = useSignup()
  const nav = useNavigation()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [workspaceName, setWorkspaceName] = useState('')

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    signup.mutate({
      name: name || undefined,
      email,
      password,
      workspaceName: workspaceName || undefined,
    })
  }

  const error = signup.error instanceof ApiError ? signup.error.message : null

  return (
    <AuthShell
      title="Create your account"
      description="Set up your workspace in a few seconds."
      footer={
        <span>
          Already have an account?{' '}
          <button
            type="button"
            className="font-medium text-primary underline-offset-4 hover:underline"
            onClick={() => nav.push('/login')}
          >
            Sign in
          </button>
        </span>
      }
    >
      <form className="space-y-4" onSubmit={onSubmit}>
        <div className="space-y-2">
          <Label htmlFor="name">Name</Label>
          <Input
            id="name"
            autoComplete="name"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="email">Email</Label>
          <Input
            id="email"
            type="email"
            autoComplete="email"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="password">Password</Label>
          <Input
            id="password"
            type="password"
            autoComplete="new-password"
            required
            minLength={8}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="workspace">Workspace name</Label>
          <Input
            id="workspace"
            placeholder="Optional — we'll create one for you"
            value={workspaceName}
            onChange={(e) => setWorkspaceName(e.target.value)}
          />
        </div>
        {error ? <p className="text-sm text-destructive">{error}</p> : null}
        <Button type="submit" className="w-full" disabled={signup.isPending}>
          {signup.isPending ? <Spinner /> : 'Create account'}
        </Button>
      </form>
    </AuthShell>
  )
}
