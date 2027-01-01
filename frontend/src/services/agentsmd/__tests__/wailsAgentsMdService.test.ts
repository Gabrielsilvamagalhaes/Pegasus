import { expect, test } from 'vitest'
import { type AgentsMdBindings, createWailsAgentsMdService } from '../wailsAgentsMdService'

test('hands each call to the backend and its answer back', async () => {
  const calls: unknown[][] = []
  const file = { hostId: 'a', hostName: 'web-1', path: '/a/AGENTS.md', text: 'x', version: 'v1' }
  const bindings: AgentsMdBindings = {
    ReadAgentsMD: async (id) => {
      calls.push(['read', id])
      return file
    },
    SaveAgentsMD: async (...sent) => {
      calls.push(['save', ...sent])
      return file
    },
    ShowAgentsMD: async (id) => {
      calls.push(['show', id])
    },
  }
  const service = createWailsAgentsMdService(bindings)
  expect(await service.read('a')).toEqual(file)
  expect(await service.save('a', 'y', 'v1')).toEqual(file)
  await service.show('a')
  expect(calls).toEqual([
    ['read', 'a'],
    ['save', 'a', 'y', 'v1'],
    ['show', 'a'],
  ])
})
