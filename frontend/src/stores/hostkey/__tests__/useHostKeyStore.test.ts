import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import {
  FakeHostKeyService,
  webKeyQuestion,
} from '../../../services/hostkey/__tests__/FakeHostKeyService'
import { useHostKeyStore } from '../useHostKeyStore'

beforeEach(() => setActivePinia(createPinia()))

function followed() {
  const service = new FakeHostKeyService()
  const store = useHostKeyStore()
  return { service, store, stop: store.follow(service) }
}

function rejection(code: string): Error {
  return new Error('x', { cause: { code, detail: 'why' } })
}

test('shows a question until it is settled, whoever settles it', () => {
  const { service, store, stop } = followed()
  service.ask(webKeyQuestion('q1'))
  service.settle('another')
  expect(store.question?.id).toBe('q1')
  service.settle('q1')
  expect(store.question).toBeNull()
  stop()
  service.ask(webKeyQuestion('q2'))
  expect(store.question).toBeNull()
})

test('shows the question asked before the window loaded, unless a newer one arrived', async () => {
  const service = new FakeHostKeyService()
  service.pending = webKeyQuestion('early')
  const store = useHostKeyStore()
  store.follow(service)
  await flushPromises()
  expect(store.question?.id).toBe('early')

  setActivePinia(createPinia())
  const reloaded = useHostKeyStore()
  reloaded.follow(service)
  service.ask(webKeyQuestion('newer'))
  await flushPromises()
  expect(reloaded.question?.id).toBe('newer')
})

test('answers the question on screen once', async () => {
  const { service, store } = followed()
  await store.answer(service, true)
  service.ask(webKeyQuestion())
  await Promise.all([store.answer(service, false), store.answer(service, true)])
  expect(service.answers).toEqual([['q1', false]])
  expect(store.question).toBeNull()
})

test('keeps the question when the answer got lost, and drops it when nobody waits', async () => {
  const { service, store } = followed()
  service.ask(webKeyQuestion())
  service.error = rejection('hostkey.unknown')
  await store.answer(service, true)
  expect(store.question?.id).toBe('q1')
  expect(store.failure?.code).toBe('hostkey.unknown')
  service.error = rejection('hostkey.not_waiting')
  await store.answer(service, true)
  expect(store.question).toBeNull()
  expect(store.failure).toBeNull()
})
