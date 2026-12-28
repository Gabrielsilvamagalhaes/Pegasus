import { expect, test } from 'vitest'
import type { AgentClient } from '../../../types/agentclients/agentClient'
import {
  type AgentClientsBindings,
  type AgentClientsEventSource,
  createWailsAgentClientsService,
} from '../wailsAgentClientsService'
import { agentClient } from './FakeAgentClientsService'

class FakeAgentClientsBindings implements AgentClientsBindings {
  clients: AgentClient[] | null = null

  async ListAgentClients(): Promise<AgentClient[] | null> {
    return this.clients
  }
}

class FakeAgentClientsEvents implements AgentClientsEventSource {
  readonly listeners = new Map<string, () => void>()

  On(name: string, listener: () => void): () => void {
    this.listeners.set(name, listener)
    return () => this.listeners.delete(name)
  }
}

test('lists the agents the backend sends', async () => {
  const bindings = new FakeAgentClientsBindings()
  const service = createWailsAgentClientsService(bindings, new FakeAgentClientsEvents())
  expect(await service.listClients()).toEqual([])
  bindings.clients = [agentClient({ sessions: 2 })]
  expect(await service.listClients()).toEqual([agentClient({ sessions: 2 })])
})

test('tells of agents and of sessions that ended, until it is unsubscribed', () => {
  const events = new FakeAgentClientsEvents()
  const service = createWailsAgentClientsService(new FakeAgentClientsBindings(), events)
  let told = 0
  const unsubscribe = service.onChanged(() => {
    told += 1
  })
  events.listeners.get('agentclients:changed')?.()
  events.listeners.get('terminal:ended')?.()
  expect(told).toBe(2)
  unsubscribe()
  expect(events.listeners.size).toBe(0)
})
