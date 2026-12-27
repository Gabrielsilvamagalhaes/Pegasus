import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeSudoService } from '../../../services/sudo/__tests__/FakeSudoService'
import { useSudoPrompt } from '../useSudoPrompt'

test('follows the prompt of its own session until the scope ends', async () => {
  const service = new FakeSudoService([
    { sessionId: 'other', state: 'rejected' },
    { sessionId: 'mine', state: 'missing' },
  ])
  const scope = effectScope()
  const state = scope.run(() => useSudoPrompt(service, 'mine'))
  expect(state?.value).toBe('')
  await flushPromises()
  expect(state?.value).toBe('missing')
  service.change({ sessionId: 'other', state: 'unreadable' })
  expect(state?.value).toBe('missing')
  service.change({ sessionId: 'mine', state: '' })
  expect(state?.value).toBe('')
  scope.stop()
  expect(service.listening).toBe(0)
})

test('a list that arrives late does not bring an answered prompt back', async () => {
  const service = new FakeSudoService([{ sessionId: 'mine', state: 'missing' }])
  const scope = effectScope()
  const state = scope.run(() => useSudoPrompt(service, 'mine'))
  service.change({ sessionId: 'mine', state: '' })
  await flushPromises()
  expect(state?.value).toBe('')
  scope.stop()
})

test('a list that fails leaves the terminal as it is', async () => {
  const service = new FakeSudoService()
  service.error = new Error('no backend')
  const scope = effectScope()
  const state = scope.run(() => useSudoPrompt(service, 'mine'))
  await flushPromises()
  service.change({ sessionId: 'mine', state: 'spent' })
  expect(state?.value).toBe('spent')
  scope.stop()
})
