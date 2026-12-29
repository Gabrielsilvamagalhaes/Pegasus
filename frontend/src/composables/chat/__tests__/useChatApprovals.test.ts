import { flushPromises } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { effectScope, shallowRef } from 'vue'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { chatItem, chatSnapshot } from '../../../services/chat/__tests__/FakeChatService'
import type { ChatSnapshot } from '../../../types/chat/chat'
import { useChatApprovals } from '../useChatApprovals'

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
