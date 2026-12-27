import { expect, test } from 'vitest'
import { type AgentAccessBindings, createWailsAgentAccessService } from '../wailsAgentAccessService'

class FakeAgentAccessBindings implements AgentAccessBindings {
  readonly switches: Record<string, boolean> = {}

  async AgentAllowed(id: string): Promise<boolean> {
    return this.switches[id] ?? false
  }

  async SetAgentAllowed(id: string, allowed: boolean): Promise<void> {
    this.switches[id] = allowed
  }
}

test('reads and writes the switch of one host', async () => {
  const service = createWailsAgentAccessService(new FakeAgentAccessBindings())
  expect(await service.isAllowed('a')).toBe(false)
  await service.setAllowed('a', true)
  expect(await service.isAllowed('a')).toBe(true)
  expect(await service.isAllowed('b')).toBe(false)
})
