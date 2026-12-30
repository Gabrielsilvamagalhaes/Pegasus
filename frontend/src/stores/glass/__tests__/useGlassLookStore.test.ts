import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeGlassLookStorage } from '../../../services/glass/__tests__/FakeGlassLookStorage'
import { defaultGlassLook } from '../../../services/glass/glassLookStorage'
import { useGlassLookStore } from '../useGlassLookStore'

beforeEach(() => setActivePinia(createPinia()))

test('changes a part of the look, and keeps it', () => {
  const storage = new FakeGlassLookStorage()
  const store = useGlassLookStore()
  store.change(storage, { wallpaper: 'dusk' })
  store.change(storage, { tint: 90 })
  expect(store.look).toEqual({ ...defaultGlassLook, wallpaper: 'dusk', tint: 90 })
  setActivePinia(createPinia())
  useGlassLookStore().load(storage)
  expect(useGlassLookStore().look).toEqual(store.look)
})
