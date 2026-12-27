import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeFontSizeStorage } from '../../../services/terminal/__tests__/FakeFontSizeStorage'
import { fontSizeLimits, useFontSizeStore } from '../useFontSizeStore'

beforeEach(() => setActivePinia(createPinia()))

test('starts from the remembered size and remembers changes', () => {
  const storage = new FakeFontSizeStorage()
  storage.saved = 18
  const fontSize = useFontSizeStore()
  fontSize.load(storage)
  fontSize.change(storage, 1)
  expect([fontSize.size, storage.saved]).toEqual([19, 19])
  fontSize.reset(storage)
  expect([fontSize.size, storage.saved]).toEqual([14, 14])
})

test('stays within the limits', () => {
  const storage = new FakeFontSizeStorage()
  const fontSize = useFontSizeStore()
  fontSize.change(storage, -100)
  expect(fontSize.size).toBe(fontSizeLimits.smallest)
  fontSize.change(storage, 100)
  expect(fontSize.size).toBe(fontSizeLimits.largest)
})
