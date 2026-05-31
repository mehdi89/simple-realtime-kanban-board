import type { StorageAdapter } from '../adapters'
import type {
  AuthResponse,
  LoginInput,
  MeResponse,
  SignupInput,
  Workspace,
} from '../types'

export const TOKEN_KEY = 'kanban.token'

/** Error carrying the HTTP status and the server's machine code (if any). */
export class ApiError extends Error {
  constructor(
    public readonly status: number,
    message: string,
    public readonly code?: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

/**
 * Typed HTTP client. The auth token is read from storage INSIDE each request
 * (never captured at construction) so a fresh login is picked up immediately
 * (AGENTS.md §6 / Multica rule).
 */
export class ApiClient {
  constructor(
    private readonly baseUrl: string,
    private readonly storage: StorageAdapter,
  ) {}

  getToken(): string | null {
    return this.storage.get(TOKEN_KEY)
  }
  setToken(token: string): void {
    this.storage.set(TOKEN_KEY, token)
  }
  clearToken(): void {
    this.storage.remove(TOKEN_KEY)
  }

  private async request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const token = this.getToken()
    const headers: Record<string, string> = { 'Content-Type': 'application/json' }
    if (token) headers.Authorization = `Bearer ${token}`

    const res = await fetch(`${this.baseUrl}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    })

    if (res.status === 204) return undefined as T

    const data = (await res.json().catch(() => null)) as
      | { error?: { message?: string; code?: string } }
      | null

    if (!res.ok) {
      const message =
        (data && data.error && data.error.message) || res.statusText || 'request failed'
      throw new ApiError(res.status, message, data?.error?.code)
    }
    return data as T
  }

  // --- auth ---
  signup(input: SignupInput): Promise<AuthResponse> {
    return this.request<AuthResponse>('POST', '/api/auth/signup', input)
  }
  login(input: LoginInput): Promise<AuthResponse> {
    return this.request<AuthResponse>('POST', '/api/auth/login', input)
  }
  me(): Promise<MeResponse> {
    return this.request<MeResponse>('GET', '/api/auth/me')
  }

  // --- workspaces ---
  listWorkspaces(): Promise<{ workspaces: Workspace[] }> {
    return this.request<{ workspaces: Workspace[] }>('GET', '/api/workspaces')
  }
  createWorkspace(input: { name: string }): Promise<{ workspace: Workspace }> {
    return this.request<{ workspace: Workspace }>('POST', '/api/workspaces', input)
  }
}
