// Domain types mirroring the server's JSON contract (see server/internal/handler).

export type Role = 'owner' | 'admin' | 'member'

export interface User {
  id: string
  email: string
  name: string
}

export interface Workspace {
  id: string
  name: string
  slug: string
  role: Role
}

export interface AuthResponse {
  token: string
  user: User
  workspaces: Workspace[]
}

export interface MeResponse {
  user: User
  workspaces: Workspace[]
}

export interface SignupInput {
  email: string
  password: string
  name?: string
  workspaceName?: string
}

export interface LoginInput {
  email: string
  password: string
}
