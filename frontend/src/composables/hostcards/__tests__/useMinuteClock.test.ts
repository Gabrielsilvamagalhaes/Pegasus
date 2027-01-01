import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope } from 'vue'
import { useMinuteClock } from '../useMinuteClock'

beforeEach(() => vi.useFakeTimers({ now: 1_000 }))
afterEach(() => vi.useRealTimers())

test('tells the time again every minute, until its scope ends', () => {
  const scope = effectScope()
  const now = scope.run(() => useMinuteClock())
  expect(now?.value).toBe(1_000)
  vi.advanceTimersByTime(60_000)
  expect(now?.value).toBe(61_000)
  scope.stop()
  expect(vi.getTimerCount()).toBe(0)
})
