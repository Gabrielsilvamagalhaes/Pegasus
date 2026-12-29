import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import {
  FakeFileIconSet,
  FakeFileIconStorage,
} from '../../../services/files/__tests__/FakeFileIcons'
import { useFileIconStore } from '../useFileIconStore'

beforeEach(() => setActivePinia(createPinia()))

test('keeps the chosen icons', () => {
  const storage = new FakeFileIconStorage()
  const store = useFileIconStore()
  store.load(storage)
  expect(store.style).toBe('material')
  store.choose(storage, 'simple')
  expect([store.style, storage.saved]).toEqual(['simple', 'simple'])
})

test('tries again after the icons did not load', async () => {
  const icons = new FakeFileIconSet()
  icons.failure = new Error('chunk missing')
  const store = useFileIconStore()
  await store.need(icons.load)
  expect(store.set).toBeNull()
  icons.failure = null
  await store.need(icons.load)
  expect(store.set).toBe(icons)
})
