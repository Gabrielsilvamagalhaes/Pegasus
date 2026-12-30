import type { ChatContextUse } from '../../types/chat/chat'

/** How near the context is to the point where Claude Code sums up the chat. */
export type ContextLevel = 'calm' | 'high' | 'full'

/**
 * How full the context is, in whole percent from 1 to 100.
 *
 * @example contextPercent({ used: 48_000, window: 200_000 }) // 24
 */
export function contextPercent({ used, window }: ChatContextUse): number {
  return Math.min(100, Math.max(1, Math.floor((used / window) * 100)))
}

/**
 * Says from which percentage on the ring draws attention.
 *
 * @example contextLevel(78) // 'high'
 */
export function contextLevel(percent: number): ContextLevel {
  if (percent >= 90) return 'full'
  return percent >= 75 ? 'high' : 'calm'
}

/**
 * Writes a number of tokens as short as Claude Code does.
 *
 * @example shortTokens(48_200) // '48K'
 */
export function shortTokens(tokens: number): string {
  if (tokens < 1000) return String(tokens)
  const thousands = Math.round(tokens / 1000)
  if (thousands < 1000) return `${thousands}K`
  return `${Number((tokens / 1_000_000).toFixed(1))}M`
}
