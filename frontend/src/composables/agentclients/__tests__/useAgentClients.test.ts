import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  agentClient,
  FakeAgentClientsService,
} from '../../../services/agentclients/__tests__/FakeAgentClientsService'
import type { AgentClient } from '../../../types/agentclients/agentClient'
import { useAgentClients } from '../useAgentClients'

/** Answers only when the test says so, in any order. */
class FakeSlowAgentClientsService extends FakeAgentClientsService {
  readonly answers: Array<(clients: AgentClient[]) => void> = []

  override listClients(): Promise<AgentClient[]> {
    return new Promise((resolve) => this.answers.push(resolve))
  }
}

function inScope(service: FakeAgentClientsService) {
  const scope = effectScope()
  const clients = scope.run(() => useAgentClients(service))
  if (!clients) throw new Error('the scope did not run; expected an active scope')
  return { clients, scope }
}

test('follows the agents until the scope ends', async () => {
  const service = new FakeAgentClientsService([agentClient()])
  const { clients, scope } = inScope(service)
  expect(clients.value).toBeNull()
  await flushPromises()
  expect(clients.value).toHaveLength(1)
  service.change([])
  await flushPromises()
  expect(clients.value).toEqual([])
  scope.stop()
  expect(service.listening).toBe(0)
})

test('an answer that comes late does not undo a later one', async () => {
  const service = new FakeSlowAgentClientsService()
  const { clients } = inScope(service)
  service.change([])
  service.answers[1]?.([agentClient({ sessions: 1 })])
  service.answers[0]?.([])
  await flushPromises()
  expect(clients.value).toEqual([agentClient({ sessions: 1 })])
})

test('keeps what it knows when a question fails', async () => {
  const service = new FakeAgentClientsService([agentClient()])
  const { clients } = inScope(service)
  await flushPromises()
  service.error = new Error('gone')
  service.change([])
  await flushPromises()
  expect(clients.value).toHaveLength(1)
})
