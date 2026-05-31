import type { StorageAdapter } from '../adapters'
import type {
  Activity,
  AuthResponse,
  Board,
  BoardView,
  Column,
  Comment,
  Issue,
  IssueDetail,
  Label,
  LoginInput,
  Member,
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

  // --- members ---
  listMembers(wsId: string): Promise<{ members: Member[] }> {
    return this.request<{ members: Member[] }>('GET', `/api/workspaces/${wsId}/members`)
  }

  // --- activity ---
  listActivity(wsId: string, limit = 50): Promise<{ activity: Activity[] }> {
    return this.request<{ activity: Activity[] }>(
      'GET',
      `/api/workspaces/${wsId}/activity?limit=${limit}`,
    )
  }

  // --- boards ---
  listBoards(wsId: string): Promise<{ boards: Board[] }> {
    return this.request<{ boards: Board[] }>('GET', `/api/workspaces/${wsId}/boards`)
  }
  createBoard(wsId: string, input: { name: string }): Promise<{ board: Board }> {
    return this.request<{ board: Board }>('POST', `/api/workspaces/${wsId}/boards`, input)
  }
  getBoard(wsId: string, boardId: string): Promise<{ board: Board }> {
    return this.request<{ board: Board }>('GET', `/api/workspaces/${wsId}/boards/${boardId}`)
  }
  updateBoard(
    wsId: string,
    boardId: string,
    input: { name?: string; position?: number },
  ): Promise<{ board: Board }> {
    return this.request<{ board: Board }>(
      'PATCH',
      `/api/workspaces/${wsId}/boards/${boardId}`,
      input,
    )
  }
  deleteBoard(wsId: string, boardId: string): Promise<void> {
    return this.request<void>('DELETE', `/api/workspaces/${wsId}/boards/${boardId}`)
  }
  boardView(wsId: string, boardId: string): Promise<BoardView> {
    return this.request<BoardView>('GET', `/api/workspaces/${wsId}/boards/${boardId}/view`)
  }

  // --- columns ---
  createColumn(wsId: string, boardId: string, input: { name: string }): Promise<{ column: Column }> {
    return this.request<{ column: Column }>(
      'POST',
      `/api/workspaces/${wsId}/boards/${boardId}/columns`,
      input,
    )
  }
  updateColumn(
    wsId: string,
    columnId: string,
    input: { name?: string; position?: number },
  ): Promise<{ column: Column }> {
    return this.request<{ column: Column }>(
      'PATCH',
      `/api/workspaces/${wsId}/columns/${columnId}`,
      input,
    )
  }
  deleteColumn(wsId: string, columnId: string): Promise<void> {
    return this.request<void>('DELETE', `/api/workspaces/${wsId}/columns/${columnId}`)
  }

  // --- issues ---
  createIssue(
    wsId: string,
    columnId: string,
    input: { title: string; content?: string },
  ): Promise<{ issue: Issue }> {
    return this.request<{ issue: Issue }>(
      'POST',
      `/api/workspaces/${wsId}/columns/${columnId}/issues`,
      input,
    )
  }
  getIssueDetail(wsId: string, issueId: string): Promise<IssueDetail> {
    return this.request<IssueDetail>('GET', `/api/workspaces/${wsId}/issues/${issueId}`)
  }
  updateIssue(
    wsId: string,
    issueId: string,
    input: { title?: string; content?: string },
  ): Promise<{ issue: Issue }> {
    return this.request<{ issue: Issue }>(
      'PATCH',
      `/api/workspaces/${wsId}/issues/${issueId}`,
      input,
    )
  }
  moveIssue(
    wsId: string,
    issueId: string,
    input: { columnId: string; position: number },
  ): Promise<{ issue: Issue }> {
    return this.request<{ issue: Issue }>(
      'POST',
      `/api/workspaces/${wsId}/issues/${issueId}/move`,
      input,
    )
  }
  assignIssue(
    wsId: string,
    issueId: string,
    input: { memberId: string | null },
  ): Promise<{ issue: Issue }> {
    return this.request<{ issue: Issue }>(
      'POST',
      `/api/workspaces/${wsId}/issues/${issueId}/assign`,
      input,
    )
  }
  deleteIssue(wsId: string, issueId: string): Promise<void> {
    return this.request<void>('DELETE', `/api/workspaces/${wsId}/issues/${issueId}`)
  }
  addIssueLabel(wsId: string, issueId: string, labelId: string): Promise<void> {
    return this.request<void>('POST', `/api/workspaces/${wsId}/issues/${issueId}/labels`, {
      labelId,
    })
  }
  removeIssueLabel(wsId: string, issueId: string, labelId: string): Promise<void> {
    return this.request<void>(
      'DELETE',
      `/api/workspaces/${wsId}/issues/${issueId}/labels/${labelId}`,
    )
  }

  // --- labels ---
  listLabels(wsId: string): Promise<{ labels: Label[] }> {
    return this.request<{ labels: Label[] }>('GET', `/api/workspaces/${wsId}/labels`)
  }
  createLabel(wsId: string, input: { name: string; color?: string }): Promise<{ label: Label }> {
    return this.request<{ label: Label }>('POST', `/api/workspaces/${wsId}/labels`, input)
  }
  updateLabel(
    wsId: string,
    labelId: string,
    input: { name?: string; color?: string },
  ): Promise<{ label: Label }> {
    return this.request<{ label: Label }>(
      'PATCH',
      `/api/workspaces/${wsId}/labels/${labelId}`,
      input,
    )
  }
  deleteLabel(wsId: string, labelId: string): Promise<void> {
    return this.request<void>('DELETE', `/api/workspaces/${wsId}/labels/${labelId}`)
  }

  // --- comments ---
  createComment(wsId: string, issueId: string, input: { content: string }): Promise<{ comment: Comment }> {
    return this.request<{ comment: Comment }>(
      'POST',
      `/api/workspaces/${wsId}/issues/${issueId}/comments`,
      input,
    )
  }
  deleteComment(wsId: string, commentId: string): Promise<void> {
    return this.request<void>('DELETE', `/api/workspaces/${wsId}/comments/${commentId}`)
  }
}
