import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent } from 'vue'
import { useStrayInputGuard } from '../useStrayInputGuard'

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

const guarded = defineComponent(() => {
  const ready = useStrayInputGuard()
  return () => String(ready.value)
})

test('becomes ready a moment after it is on screen', async () => {
  const wrapper = mount(guarded)
  await vi.advanceTimersByTimeAsync(600)
  expect(wrapper.text()).toBe('false')
  await vi.advanceTimersByTimeAsync(200)
  expect(wrapper.text()).toBe('true')
})

test('leaves no timer behind', () => {
  mount(guarded).unmount()
  expect(vi.getTimerCount()).toBe(0)
})
