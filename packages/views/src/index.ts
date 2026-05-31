// @kanban/views — business pages, one per route. ZERO next/*, ZERO
// react-router-dom; navigate via core's NavigationAdapter. Read data via core
// hooks, never direct store imports (AGENTS.md §6).
export { LoginView } from './auth/LoginView'
export { SignupView } from './auth/SignupView'
export { DashboardView } from './dashboard/DashboardView'
export { BoardsListView } from './board/BoardsListView'
export { BoardView } from './board/BoardView'
export { IssueModal } from './board/IssueModal'
