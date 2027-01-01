import { expect, it } from 'vitest'
import {
  approvalRequest,
  queryRequest,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { chatAgent } from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { isRequestOfAgent } from '../isRequestOfAgent'

it('tells a command by its terminal, and a query by who asked', () => {
  const agent = chatAgent(1, { sessions: ['s1'], client: 'agent-1-a' })
  expect(isRequestOfAgent(approvalRequest('ls', { sessionId: 's1' }), agent)).toBe(true)
  expect(isRequestOfAgent(approvalRequest('ls', { sessionId: 's2' }), agent)).toBe(false)
  expect(isRequestOfAgent(queryRequest('SELECT 1'), agent)).toBe(true)
  const other = queryRequest('SELECT 1', { sessionId: 's1', client: 'agent-2-b' })
  expect(isRequestOfAgent(other, agent)).toBe(false)
  const absent = chatAgent(2)
  expect(isRequestOfAgent(queryRequest('SELECT 1', { client: '' }), absent)).toBe(false)
})
