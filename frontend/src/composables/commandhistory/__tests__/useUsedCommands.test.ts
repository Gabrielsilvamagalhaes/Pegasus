import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeCommandHistoryService } from '../../../services/commandhistory/__tests__/FakeCommandHistoryService'
import { useUsedCommands } from '../useUsedCommands'

beforeEach(() => setActivePinia(createPinia()))

test('two terminals of a host share its commands', async () => {
  const service = new FakeCommandHistoryService()
  service.commands.a = ['ls']
  const first = useUsedCommands(service, 'a')
  const second = useUsedCommands(service, 'a')
  await flushPromises()
  first?.onRun('df -h')
  await flushPromises()
  expect(second?.latestFirst()).toEqual(['df -h', 'ls'])
})

test('a server that is not saved has none', () => {
  expect(useUsedCommands(new FakeCommandHistoryService(), '')).toBeUndefined()
  expect(useUsedCommands(null, 'a')).toBeUndefined()
})

test('a history that cannot be read suggests nothing', async () => {
  const service = new FakeCommandHistoryService()
  service.error = new Error('disk full')
  const commands = useUsedCommands(service, 'a')
  await flushPromises()
  expect(commands?.latestFirst()).toEqual([])
})
