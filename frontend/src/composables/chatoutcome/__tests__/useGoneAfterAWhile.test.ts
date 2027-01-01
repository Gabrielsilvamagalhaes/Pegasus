import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope, nextTick, shallowRef } from 'vue'
import { useGoneAfterAWhile } from '../useGoneAfterAWhile'

let hasFocus = true
let isHeld = false
let scope = effectScope()

beforeEach(() => {
  hasFocus = true
  isHeld = false
  scope = effectScope()
  vi.useFakeTimers()
  vi.spyOn(document, 'hasFocus').mockImplementation(() => hasFocus)
})

afterEach(() => {
  scope.stop()
  vi.useRealTimers()
  vi.restoreAllMocks()
})

function showing(first: string) {
  const shown = shallowRef<string | null>(first)
  const leave = () => {
    shown.value = null
  }
  scope.run(() => useGoneAfterAWhile(shown, 10, () => isHeld, leave))
  return shown
}

test('goes after the seconds', () => {
  const shown = showing('a')
  vi.advanceTimersByTime(9000)
  expect(shown.value).toBe('a')
  vi.advanceTimersByTime(1000)
  expect(shown.value).toBeNull()
})

test('waits for the focus of the window and for the user to leave it', () => {
  const shown = showing('a')
  hasFocus = false
  vi.advanceTimersByTime(60_000)
  hasFocus = true
  isHeld = true
  vi.advanceTimersByTime(60_000)
  isHeld = false
  vi.advanceTimersByTime(9000)
  expect(shown.value).toBe('a')
  vi.advanceTimersByTime(1000)
  expect(shown.value).toBeNull()
})

test('another one has the whole time', async () => {
  const shown = showing('a')
  vi.advanceTimersByTime(8000)
  shown.value = 'b'
  await nextTick()
  vi.advanceTimersByTime(9000)
  expect(shown.value).toBe('b')
  vi.advanceTimersByTime(1000)
  expect(shown.value).toBeNull()
})
