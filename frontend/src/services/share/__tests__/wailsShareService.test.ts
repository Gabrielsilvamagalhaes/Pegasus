import { expect, test } from 'vitest'
import type { ShareAgent } from '../../../types/share/share'
import { createWailsShareService, type ShareBindings } from '../wailsShareService'
import { shareAgent } from './FakeShareService'

class FakeShareBindings implements ShareBindings {
  agents: ShareAgent[] | null = null
  tabs: string[] | null = null
  readonly calls: string[][] = []

  async ListShareAgents(id: string): Promise<ShareAgent[] | null> {
    this.calls.push(['list', id])
    return this.agents
  }

  async ShareTab(id: string, agent: string): Promise<void> {
    this.calls.push(['share', id, agent])
  }

  async StopSharingTab(id: string): Promise<void> {
    this.calls.push(['stop', id])
  }

  async OfferedTabs(): Promise<{ tabs: string[] | null; chosen: string }> {
    return { tabs: this.tabs, chosen: '' }
  }

  async ChooseOfferedTab(anchor: string, chosen: string): Promise<void> {
    this.calls.push(['choose', anchor, chosen])
  }
}

test('passes every call on, and an empty answer is a list', async () => {
  const bindings = new FakeShareBindings()
  const service = createWailsShareService(bindings)
  expect(await service.listAgents('s')).toEqual([])
  expect(await service.offeredTabs('s')).toEqual({ tabs: [], chosen: '' })
  bindings.agents = [shareAgent('a')]
  bindings.tabs = ['s']
  expect(await service.listAgents('s')).toEqual([shareAgent('a')])
  expect(await service.offeredTabs('s')).toEqual({ tabs: ['s'], chosen: '' })
  await service.share('s', 'a')
  await service.chooseTab('s', 'other')
  await service.stop('s')
  expect(bindings.calls.slice(2)).toEqual([
    ['share', 's', 'a'],
    ['choose', 's', 'other'],
    ['stop', 's'],
  ])
})
