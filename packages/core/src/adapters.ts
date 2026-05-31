// Platform seams. core depends on these interfaces, never on localStorage or a
// router directly (AGENTS.md §6). The host app (apps/web) supplies concrete
// implementations.

/** Synchronous key/value storage for the auth token. */
export interface StorageAdapter {
  get(key: string): string | null
  set(key: string, value: string): void
  remove(key: string): void
}

/** Imperative navigation, decoupled from any router. */
export interface NavigationAdapter {
  push(path: string): void
  replace(path: string): void
}
