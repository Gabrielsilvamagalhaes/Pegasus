import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { chatOutcome } from '../../../services/chatoutcome/__tests__/FakeChatOutcomeService'
import { useChatOutcomeStore } from '../useChatOutcomeStore'

beforeEach(() => setActivePinia(createPinia()))

test('keeps what is unread for each agent until it is read', () => {
  const store = useChatOutcomeStore()
  store.add(chatOutcome({ agent: 1, kind: 'failed' }))
  store.add(chatOutcome({ agent: 2 }))
  expect(store.hasFailed).toBe(true)
  store.read(1)
  expect([...store.unread]).toEqual([[2, 'finished']])
  expect(store.hasFailed).toBe(false)
})

test('forgets agents that are closed', () => {
  const store = useChatOutcomeStore()
  store.add(chatOutcome({ agent: 1 }))
  store.add(chatOutcome({ agent: 3 }))
  store.keepOnly([1, 2])
  expect([...store.unread.keys()]).toEqual([1])
})

test('tells of the last one until it is dismissed, which reads nothing', () => {
  const store = useChatOutcomeStore()
  store.add(chatOutcome())
  store.tell(chatOutcome())
  store.tell(chatOutcome({ agent: 2 }))
  expect(store.told?.agent).toBe(2)
  store.dismiss()
  expect(store.told).toBeNull()
  expect(store.unread.size).toBe(1)
})
