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

export interface Board {
  id: string
  workspaceId: string
  name: string
  position: number
  createdAt: string
  updatedAt: string
}

export interface Column {
  id: string
  boardId: string
  name: string
  position: number
  createdAt: string
}

export interface Issue {
  id: string
  workspaceId: string
  boardId: string
  columnId: string
  title: string
  content: string
  position: number
  assigneeType: string | null
  assigneeId: string | null
  creatorType: string
  creatorId: string
  createdAt: string
  updatedAt: string
}

export interface Label {
  id: string
  workspaceId: string
  name: string
  color: string
  createdAt: string
}

export interface Comment {
  id: string
  issueId: string
  authorType: string
  authorId: string
  content: string
  createdAt: string
}

export interface Member {
  memberId: string
  userId: string
  name: string
  email: string
  role: Role
}

export interface BoardView {
  board: Board
  columns: Column[]
  issues: Issue[]
  issueLabels: { issueId: string; labelId: string }[]
}

export interface IssueDetail {
  issue: Issue
  labels: Label[]
  comments: Comment[]
}

export interface Activity {
  id: string
  workspaceId: string
  actorType: string
  actorId: string
  resource: string
  action: string
  boardId: string | null
  issueId: string | null
  createdAt: string
  actorName: string
  actorEmail: string
}
