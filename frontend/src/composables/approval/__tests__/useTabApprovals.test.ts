import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope, ref } from 'vue'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import type { SessionTab } from '../../../types/tabs/tab'
import { useTabApprovals } from '../useTabApprovals'

function follow(service: FakeApprovalService) {
  const scope = effectScope()
  const tab = ref<SessionTab>({ ...liveSession('agents'), tabId: 't', endReason: null })
  const waiting = scope.run(() => useTabApprovals(service, () => tab.value))
  if (!waiting) throw new Error('scope returned nothing; expected the requests')
  return { scope, tab, ids: () => waiting.value.map(({ id }) => id) }
}

test('holds the requests of its session only, whenever they were asked', async () => {
  const early = approvalRequest('early')
  const service = new FakeApprovalService([early, approvalRequest('x', { sessionId: 'other' })])
  const { ids } = follow(service)
  service.ask(approvalRequest('late'))
  service.ask(approvalRequest('y', { sessionId: 'other' }))
  await flushPromises()
  expect(ids().sort()).toEqual(['request-early', 'request-late'])
  service.drop('request-early')
  expect(ids()).toEqual(['request-late'])
})

test('a request that ended while the list was on its way does not come back', async () => {
  const service = new FakeApprovalService([approvalRequest('gone')])
  const { ids } = follow(service)
  service.drop('request-gone')
  await flushPromises()
  expect(ids()).toEqual([])
})

test('stops listening with its scope', () => {
  const service = new FakeApprovalService()
  const { scope } = follow(service)
  expect(service.listening).toBe(2)
  scope.stop()
  expect(service.listening).toBe(0)
})

test('a session that ended waits for nothing', async () => {
  const { tab, ids } = follow(new FakeApprovalService([approvalRequest('ls')]))
  await flushPromises()
  expect(ids()).toEqual(['request-ls'])
  tab.value = { ...tab.value, endReason: 'exited' }
  expect(ids()).toEqual([])
})
