// Fractional ordering. Inserting between two neighbors takes the midpoint, so a
// drag-reorder is a single-row update — never a full reindex (AGENTS.md §5).
// Mirrors the server's append step.
export const POSITION_STEP = 1024

/**
 * Position to place an item between `prev` and `next` (either may be null when
 * dropping at an edge / into an empty column).
 */
export function fractionalPosition(prev: number | null, next: number | null): number {
  if (prev == null && next == null) return POSITION_STEP
  if (prev == null) return (next as number) / 2
  if (next == null) return prev + POSITION_STEP
  return (prev + next) / 2
}
