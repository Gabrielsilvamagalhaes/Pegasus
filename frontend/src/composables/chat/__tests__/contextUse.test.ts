import { expect, it } from 'vitest'
import { contextLevel, contextPercent, shortTokens } from '../contextUse'

it.each([
  [{ used: 48_000, window: 200_000 }, 24, 'calm'],
  [{ used: 149_000, window: 200_000 }, 74, 'calm'],
  [{ used: 150_000, window: 200_000 }, 75, 'high'],
  [{ used: 179_900, window: 200_000 }, 89, 'high'],
  [{ used: 180_000, window: 200_000 }, 90, 'full'],
  [{ used: 230_000, window: 200_000 }, 100, 'full'],
])('says how full %o is', (use, percent, level) => {
  expect(contextPercent(use)).toBe(percent)
  expect(contextLevel(percent)).toBe(level)
})

it('shows a chat that has begun as one percent at least', () => {
  expect(contextPercent({ used: 900, window: 1_000_000 })).toBe(1)
})

it.each([
  [940, '940'],
  [12_502, '13K'],
  [200_000, '200K'],
  [999_700, '1M'],
  [1_000_000, '1M'],
  [1_250_000, '1.3M'],
])('writes %i tokens as %s', (tokens, text) => {
  expect(shortTokens(tokens)).toBe(text)
})
