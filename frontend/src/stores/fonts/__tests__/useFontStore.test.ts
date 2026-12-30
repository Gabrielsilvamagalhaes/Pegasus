import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeFontStorage } from '../../../services/fonts/__tests__/FakeFontStorage'
import { useFontStore } from '../useFontStore'

beforeEach(() => setActivePinia(createPinia()))

test('loads the saved font and saves each change', () => {
  const storage = new FakeFontStorage()
  storage.saved = { family: 'Fira Code', isInWholeWindow: true }
  const store = useFontStore()
  store.load(storage)
  store.change(storage, { family: 'Cascadia Code' })
  expect(store.chosen).toEqual({ family: 'Cascadia Code', isInWholeWindow: true })
  expect(storage.saved).toEqual(store.chosen)
})
