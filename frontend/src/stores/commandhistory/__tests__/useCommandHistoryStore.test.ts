import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeCommandHistoryService } from '../../../services/commandhistory/__tests__/FakeCommandHistoryService'
import { useCommandHistoryStore } from '../useCommandHistoryStore'

beforeEach(() => setActivePinia(createPinia()))

test('has the latest command first, once, and by host', async () => {
  const store = useCommandHistoryStore()
  const service = new FakeCommandHistoryService()
  service.commands.a = ['df -h', 'ls']
  await store.load(service, 'a')
  await store.remember(service, 'a', 'ls')
  expect(store.commandsOf('a')).toEqual(['ls', 'df -h'])
  expect(store.commandsOf('b')).toEqual([])
})

test('does not know a command that was not kept', async () => {
  const store = useCommandHistoryStore()
  const service = new FakeCommandHistoryService()
  service.refused.add('mysql -phunter2')
  await store.remember(service, 'a', 'mysql -phunter2')
  expect(store.commandsOf('a')).toEqual([])
})

test('forgets the commands of one host', async () => {
  const store = useCommandHistoryStore()
  const service = new FakeCommandHistoryService()
  await store.remember(service, 'a', 'ls')
  await store.remember(service, 'b', 'ls')
  await store.forget(service, 'a')
  expect([store.commandsOf('a'), store.commandsOf('b')]).toEqual([[], ['ls']])
})
