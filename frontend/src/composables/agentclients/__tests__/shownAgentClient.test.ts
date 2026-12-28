import { expect, test } from 'vitest'
import { agentClient } from '../../../services/agentclients/__tests__/FakeAgentClientsService'
import { shownAgentClient } from '../shownAgentClient'

test('shows the start of the ID, the day and time it connected, and its sessions', () => {
  const connectedAt = 1798362000000
  expect(shownAgentClient(agentClient({ connectedAt, sessions: 2 }))).toEqual({
    id: 'K7Q2ABCD',
    since: new Date(connectedAt).toLocaleString(),
    sessions: 2,
  })
})
