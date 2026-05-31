import { cn } from './lib/cn'

export interface AvatarProps {
  name: string
  size?: number
  className?: string
}

const PALETTE = [
  '#ef4444',
  '#f59e0b',
  '#10b981',
  '#3b82f6',
  '#6366f1',
  '#8b5cf6',
  '#ec4899',
  '#14b8a6',
]

/** Deterministic 32-bit string hash (djb2-style) for stable color selection. */
function hash(name: string): number {
  let h = 0
  for (let i = 0; i < name.length; i++) {
    h = (h << 5) - h + name.charCodeAt(i)
    h |= 0
  }

  return Math.abs(h)
}

/** Up to two initials from the first and last whitespace-separated tokens. */
function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean)
  if (parts.length === 0) return '?'
  const first = parts[0]?.[0] ?? ''
  const last = parts.length > 1 ? (parts[parts.length - 1]?.[0] ?? '') : ''

  return (first + last).toUpperCase()
}

export function Avatar({ name, size = 28, className }: AvatarProps) {
  const background = PALETTE[hash(name) % PALETTE.length]

  return (
    <span
      className={cn(
        'inline-flex shrink-0 items-center justify-center rounded-full font-medium text-white',
        className,
      )}
      style={{ width: size, height: size, fontSize: size * 0.4, background }}
      title={name}
    >
      {initials(name)}
    </span>
  )
}
