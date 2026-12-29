import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { nextTick } from 'vue'
import { FakeThemeStorage } from '../../../services/themes/__tests__/FakeThemeStorage'
import { useThemeStore } from '../../../stores/themes/useThemeStore'
import { useThemePainting } from '../useThemePainting'

beforeEach(() => setActivePinia(createPinia()))

test('paints the saved theme at once and what is chosen or edited later', async () => {
  const storage = new FakeThemeStorage()
  storage.saved = { chosen: 'nord', own: [] }
  const root = document.createElement('div')
  const painting = useThemePainting(storage, root)
  const painted = (name: string) => root.style.getPropertyValue(name)
  expect(painted('--surface')).toBe('#2e3440')
  expect(painted('color-scheme')).toBe('dark')

  const store = useThemeStore()
  store.choose(storage, 'pegasus-light')
  await nextTick()
  expect(painted('--surface')).toBe('#ffffff')
  expect(painted('color-scheme')).toBe('light')

  store.edit('Mine')
  store.change({ window: { ...store.shown.window, surface: '#fafafa' } })
  await nextTick()
  expect(painted('--surface')).toBe('#fafafa')
  painting.stop()
})
