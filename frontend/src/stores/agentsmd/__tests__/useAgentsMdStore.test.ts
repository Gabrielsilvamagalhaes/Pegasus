import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useAgentsMdStore } from '../useAgentsMdStore'

beforeEach(() => setActivePinia(createPinia()))

test('remembers which file was saved until another one opens', () => {
  const store = useAgentsMdStore()
  store.open({ id: 'a', name: 'db-1' })
  store.closeSaved()
  expect([store.opened, store.savedId]).toEqual([null, 'a'])
  store.open({ id: 'b', name: 'web-1' })
  expect([store.opened?.id, store.savedId]).toEqual(['b', null])
  store.hasUnsaved = true
  store.open({ id: 'a', name: 'db-1' })
  expect(store.opened?.id).toBe('b')
  store.close()
  expect([store.opened, store.savedId]).toEqual([null, null])
})
