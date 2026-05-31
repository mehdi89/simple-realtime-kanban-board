import { type FormEvent, useState } from 'react'
import { ApiError, useLogin, useNavigation } from '@kanban/core'
import { Button, Input, Label, Spinner } from '@kanban/ui'
import { AuthShell } from './auth-shell'

export function LoginView() {
  const login = useLogin()
  const nav = useNavigation()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    login.mutate({ email, password })
  }

  const error = login.error instanceof ApiError ? login.error.message : null

  return (
    <AuthShell
      title="Sign in"
      description="Welcome back. Enter your details to continue."
      footer={
        <span>
          New here?{' '}
          <button
            type="button"
            className="font-medium text-primary underline-offset-4 hover:underline"
            onClick={() => nav.push('/signup')}
          >
            Create an account
          </button>
        </span>
      }
    >
      <form className="space-y-4" onSubmit={onSubmit}>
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
            autoComplete="current-password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </div>
        {error ? <p className="text-sm text-destructive">{error}</p> : null}
        <Button type="submit" className="w-full" disabled={login.isPending}>
          {login.isPending ? <Spinner /> : 'Sign in'}
        </Button>
      </form>
    </AuthShell>
  )
}
