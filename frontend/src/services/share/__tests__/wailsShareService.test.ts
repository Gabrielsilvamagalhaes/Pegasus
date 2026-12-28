import { expect, test } from 'vitest'
import type { AgentClient } from '../../../types/agentclients/agentClient'
import type { OfferedTab } from '../../../types/share/share'
import { createWailsShareService, type ShareBindings } from '../wailsShareService'
import { shareAgent } from './FakeShareService'

class FakeShareBindings implements ShareBindings {
  agents: AgentClient[] | null = null
  tabs: OfferedTab[] | null = null
  readonly calls: string[][] = []

  async ListShareAgents(id: string): Promise<AgentClient[] | null> {
    this.calls.push(['list', id])
    return this.agents
  }

  async ShareTab(id: string, agent: string): Promise<void> {
    this.calls.push(['share', id, agent])
  }

  async StopSharingTab(id: string): Promise<void> {
    this.calls.push(['stop', id])
  }

  async OfferedTabs(): Promise<{ agent: AgentClient; tabs: OfferedTab[] | null }> {
    return { agent: shareAgent('a'), tabs: this.tabs }
  }
}

test('passes every call on, and an empty answer is a list', async () => {
  const bindings = new FakeShareBindings()
  const service = createWailsShareService(bindings)
  expect(await service.listAgents('s')).toEqual([])
  expect(await service.offeredTabs('s')).toEqual({ agent: shareAgent('a'), tabs: [] })
  bindings.agents = [shareAgent('a')]
  bindings.tabs = [{ id: 's', isBusy: true }]
  expect(await service.listAgents('s')).toEqual([shareAgent('a')])
  expect(await service.offeredTabs('s')).toEqual({
    agent: shareAgent('a'),
    tabs: [{ id: 's', isBusy: true }],
  })
  await service.share('s', 'a')
  await service.stop('s')
  expect(bindings.calls.slice(2)).toEqual([
    ['share', 's', 'a'],
    ['stop', 's'],
  ])
})
