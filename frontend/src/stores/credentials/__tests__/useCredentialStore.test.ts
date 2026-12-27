import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { questionFixture } from '../../../services/credentials/__tests__/FakeCredentialService'
import { useCredentialStore } from '../useCredentialStore'

beforeEach(() => setActivePinia(createPinia()))

function storeWithTwo() {
  const store = useCredentialStore()
  store.ask({ ...questionFixture(), takesFocus: true })
  store.ask({ ...questionFixture({ questionId: 'q2', hostId: 'b' }), takesFocus: true })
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
