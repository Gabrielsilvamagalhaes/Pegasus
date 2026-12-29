import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useAskingLevelStore } from '../useAskingLevelStore'

beforeEach(() => setActivePinia(createPinia()))

test('keeps the level a host had before auto mode, for that host alone', () => {
  const store = useAskingLevelStore()
  store.note('a', 'approve_all')
  store.note('a', 'automatic')
  store.note('b', 'automatic')
  expect([store.levelOf('a'), store.levelOf('b')]).toEqual(['approve_all', 'allowlist'])
})
