import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  FakeTakeoverService,
  userControl,
} from '../../../services/takeover/__tests__/FakeTakeoverService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import type { SessionTab } from '../../../types/tabs/tab'
import { useSharedTab } from '../useSharedTab'

function follow(service: FakeTakeoverService, over: Partial<SessionTab> = {}) {
  const tab: SessionTab = { ...liveSession('mine'), tabId: 't', endReason: null, ...over }
  const scope = effectScope()
  const isShared = scope.run(() => useSharedTab(service, () => tab))
  if (!isShared) throw new Error('scope returned nothing; expected whether the tab is shared')
  return { scope, isShared }
}

test('a tab of the user is shared while it has an agent', async () => {
  const service = new FakeTakeoverService([userControl({ sessionId: 'mine' })])
  const { scope, isShared } = follow(service)
  expect(isShared.value).toBe(false)
  await flushPromises()
  expect(isShared.value).toBe(true)
  service.change(userControl({ sessionId: 'mine', controller: 'agent' }))
  service.change(userControl({ sessionId: 'other', agentGone: true }))
  expect(isShared.value).toBe(true)
  service.change(userControl({ sessionId: 'mine', agentGone: true }))
  expect(isShared.value).toBe(false)
  scope.stop()
  expect(service.listening).toBe(0)
})

test('a list that was on its way does not share a tab again', async () => {
  const service = new FakeTakeoverService([userControl({ sessionId: 'mine' })])
  const { isShared } = follow(service)
  service.change(userControl({ sessionId: 'mine', agentGone: true }))
  await flushPromises()
  expect(isShared.value).toBe(false)
})

test('the tab of an agent and one that ended are not shared', async () => {
  const service = new FakeTakeoverService([userControl({ sessionId: 'mine' })])
  const agents = follow(service, { opener: 'agent' })
  const ended = follow(service, { endReason: 'exited' })
  await flushPromises()
  expect([agents.isShared.value, ended.isShared.value]).toEqual([false, false])
})
