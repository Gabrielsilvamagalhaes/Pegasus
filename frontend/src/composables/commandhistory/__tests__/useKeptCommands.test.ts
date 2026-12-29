import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeCommandHistoryService } from '../../../services/commandhistory/__tests__/FakeCommandHistoryService'
import { useKeptCommands } from '../useKeptCommands'

beforeEach(() => setActivePinia(createPinia()))

test('counts the commands, and keeps them when they could not be forgotten', async () => {
  const service = new FakeCommandHistoryService()
  service.commands.a = ['ls', 'df -h']
  const { count, failure, forget } = useKeptCommands(service, 'a')
  await flushPromises()
  service.error = new Error('disk full')
  await forget()
  expect([count.value, failure.value?.detail]).toEqual([2, 'disk full'])
  service.error = null
  await forget()
  expect([count.value, failure.value]).toEqual([0, null])
})
