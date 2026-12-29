import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeCommandHistoryService } from '../../../services/commandhistory/__tests__/FakeCommandHistoryService'
import { useSuggestedCommands } from '../useSuggestedCommands'
import { useUsedCommands } from '../useUsedCommands'

beforeEach(() => setActivePinia(createPinia()))

test('changes reach the open terminals of the host, with the added ones first', async () => {
  const service = new FakeCommandHistoryService()
  service.commands.a = ['ls', 'df -h']
  const terminal = useUsedCommands(service, 'a')
  const { add, replace, remove, forget } = useSuggestedCommands(service, 'a')
  await flushPromises()
  await add('uptime')
  await replace('df -h', 'df -h /srv')
  expect(terminal?.bestFirst()).toEqual(['df -h /srv', 'uptime', 'ls'])
  await remove('uptime')
  await forget()
  expect(terminal?.bestFirst()).toEqual(['df -h /srv'])
})

test('keeps the commands when a change fails, and tells why until the next one', async () => {
  const service = new FakeCommandHistoryService()
  service.commands.a = ['ls']
  const { commands, failure, forget } = useSuggestedCommands(service, 'a')
  await flushPromises()
  service.error = new Error('disk full')
  expect(await forget()).toBe(false)
  expect([commands.value.ran, failure.value?.detail]).toEqual([['ls'], 'disk full'])
  service.error = null
  expect(await forget()).toBe(true)
  expect([commands.value.ran, failure.value]).toEqual([[], null])
})
