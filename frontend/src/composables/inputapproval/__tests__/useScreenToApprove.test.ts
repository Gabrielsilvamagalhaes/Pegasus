import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import { FakeApprovalService } from '../../../services/approval/__tests__/FakeApprovalService'
import { htopScreen } from '../../../services/inputapproval/__tests__/screenSamples'
import { type FollowedScreen, useScreenToApprove } from '../useScreenToApprove'

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

async function follow(service: FakeApprovalService) {
  const isShown = ref(true)
  let followed = {} as FollowedScreen
  const host = defineComponent(() => {
    followed = useScreenToApprove(service, 'r', () => isShown.value)
    return () => h('div')
  })
  const wrapper = mount(host)
  await vi.advanceTimersByTimeAsync(0)
  return { ...followed, isShown, wrapper }
}

test('follows the screen, and tells for a moment that the program moved', async () => {
  const service = new FakeApprovalService()
  service.screen = htopScreen()
  const { screen, hasJustMoved } = await follow(service)
  expect(screen.value?.version).toBe(1)
  service.screen = htopScreen({ rows: [] })
  await vi.advanceTimersByTimeAsync(400)
  expect(screen.value?.rows).toEqual([])
  expect(hasJustMoved.value).toBe(false)
  service.screen = htopScreen({ version: 2 })
  await vi.advanceTimersByTimeAsync(400)
  expect(hasJustMoved.value).toBe(true)
  await vi.advanceTimersByTimeAsync(700)
  expect(hasJustMoved.value).toBe(false)
})

test('looks at nothing behind another tab, nor once it is gone', async () => {
  const service = new FakeApprovalService()
  service.screen = htopScreen()
  const { screen, isShown, wrapper } = await follow(service)
  isShown.value = false
  service.screen = htopScreen({ version: 2 })
  await vi.advanceTimersByTimeAsync(2000)
  expect(screen.value?.version).toBe(1)
  isShown.value = true
  await vi.advanceTimersByTimeAsync(400)
  expect(screen.value?.version).toBe(2)
  wrapper.unmount()
  expect(vi.getTimerCount()).toBe(0)
})

test('goes on after a look that failed', async () => {
  const service = new FakeApprovalService()
  service.error = new Error('x', { cause: { code: 'approval.not_pending', detail: '' } })
  const { screen, failure } = await follow(service)
  expect(failure.value?.code).toBe('approval.not_pending')
  service.screen = htopScreen()
  await vi.advanceTimersByTimeAsync(400)
  expect(failure.value).toBeNull()
  expect(screen.value).not.toBeNull()
})
