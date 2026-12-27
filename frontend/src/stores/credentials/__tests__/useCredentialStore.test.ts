import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { questionFixture } from '../../../services/credentials/__tests__/FakeCredentialService'
import { useCredentialStore } from '../useCredentialStore'

beforeEach(() => setActivePinia(createPinia()))

function storeWithTwo() {
  const store = useCredentialStore()
  store.ask(questionFixture())
  store.ask(questionFixture({ questionId: 'q2', hostId: 'b' }))
  return store
}

test('a question stays on screen while others arrive, and gives way when settled', () => {
  const store = storeWithTwo()
  expect(store.current?.questionId).toBe('q1')
  store.settle('q1')
  expect(store.current?.questionId).toBe('q2')
  store.settle('q2')
  expect(store.current).toBeNull()
})

test('a host brings its question to the screen, if it has one', () => {
  const store = storeWithTwo()
  store.showHost('b')
  expect(store.current?.questionId).toBe('q2')
  store.showHost('c')
  expect(store.current?.questionId).toBe('q2')
})

test('leaving a host takes its question off the screen, but not one of the agent', () => {
  const store = storeWithTwo()
  store.leaveHost('a')
  expect(store.current).toMatchObject({ questionId: 'q2', previous: 'db-1' })
  store.showHost('a')
  expect(store.current?.questionId).toBe('q2')
  store.ask(questionFixture({ questionId: 'q3', hostId: 'c', opener: 'agent' }))
  store.settle('q2')
  store.leaveHost('c')
  expect(store.current?.questionId).toBe('q3')
})
