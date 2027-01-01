import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import { FakeResizeObserver } from '../approval/__tests__/FakeResizeObserver'
import { useElementHeight } from '../useElementHeight'

beforeEach(() => {
  FakeResizeObserver.live.clear()
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
})
afterEach(() => vi.unstubAllGlobals())

function elementOf(height: number): HTMLElement {
  const element = document.createElement('div')
  Object.defineProperty(element, 'offsetHeight', { get: () => height })
  return element
}

test('follows the element that is there, and is 0 without one', async () => {
  const element = ref<HTMLElement | null>(null)
  const scope = effectScope()
  const height = scope.run(() => useElementHeight(element))
  expect(height?.value).toBe(0)
  element.value = elementOf(74)
  await nextTick()
  expect(height?.value).toBe(74)
  element.value = null
  await nextTick()
  expect(height?.value).toBe(0)
  scope.stop()
  expect(FakeResizeObserver.live.size).toBe(0)
})
