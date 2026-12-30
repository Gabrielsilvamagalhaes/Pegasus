import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeTrayService } from '../../../services/tray/__tests__/FakeTrayService'
import { useWindowClosing } from '../useWindowClosing'

test('shows what is saved, also when a change is not', async () => {
  const service = new FakeTrayService()
  const { state, failure, choose } = useWindowClosing(service)
  expect(state.value).toBeNull()
  await choose(false)
  expect(state.value).toEqual({ isAvailable: true, keepsRunning: false })
  service.error = new Error('disk full')
  await choose(true)
  await flushPromises()
  expect([state.value?.keepsRunning, failure.value?.detail]).toEqual([false, 'disk full'])
})
