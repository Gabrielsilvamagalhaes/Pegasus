import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { useAttachChoice } from '../useAttachChoice'

test('is settled only while the backend has the choice on screen', async () => {
  const service = new FakeShareService([], { tabs: ['a', 'b'], chosen: '' })
  const { tabs, picked, isSettled, pick } = useAttachChoice(service, 'a')
  await flushPromises()
  expect(tabs.value).toEqual(['a', 'b'])
  expect(isSettled.value).toBe(false)
  const first = pick('a')
  const second = pick('b')
  expect([picked.value, isSettled.value]).toEqual(['b', false])
  await Promise.all([first, second])
  expect([picked.value, isSettled.value]).toEqual(['b', true])
  expect(service.calls).toEqual(['choose a', 'choose b'])
})
