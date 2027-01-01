import { flushPromises } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { effectScope, shallowRef } from 'vue'
import {
  approvalRequest,
  FakeApprovalService,
  queryRequest,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { chatItem, chatSnapshot } from '../../../services/chat/__tests__/FakeChatService'
import type { ChatSnapshot } from '../../../types/chat/chat'
import { holdsUp, useChatApprovals } from '../useChatApprovals'

it('shows the requests that hold up the chat, and no others', async () => {
  const mine = approvalRequest('truncate', { sessionId: 's1' })
  const service = new FakeApprovalService([mine, approvalRequest('reboot', { sessionId: 's2' })])
  const running = chatItem({ kind: 'command', state: 'running', sessionId: 's1' })
  const chat = shallowRef<ChatSnapshot | null>(chatSnapshot({ items: [running] }))
  const scope = effectScope()
  const requests = scope.run(() => useChatApprovals(service, chat))
  await flushPromises()
  expect(requests?.value).toEqual([mine])
  chat.value = chatSnapshot({ items: [{ ...running, state: 'done' }] })
  expect(requests?.value).toEqual([])
  scope.stop()
})

it.each([
  ['the query that waits', {}, true],
  ['one that ended', { state: 'denied' }, false],
  ['another text', { text: 'SELECT 2' }, false],
  ['another connection', { connectionId: 'd2' }, false],
  ['a look at the tables', { kind: 'tool', text: '' }, false],
] as const)('tells %s', (_, over, want) => {
  const query = { kind: 'query', state: 'running', text: 'SELECT 1', connectionId: 'd1' } as const
  const item = chatItem({ ...query, ...over })
  expect(holdsUp(queryRequest('SELECT 1', { sessionId: '' }), item)).toBe(want)
  expect(holdsUp(approvalRequest('SELECT 1'), item)).toBe(false)
})
