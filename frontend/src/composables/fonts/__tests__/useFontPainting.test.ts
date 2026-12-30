import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeFontStorage } from '../../../services/fonts/__tests__/FakeFontStorage'
import { FakeFontLoader } from '../../../services/terminal/__tests__/FakeFontLoader'
import { useFontStore } from '../../../stores/fonts/useFontStore'
import { useFontPainting } from '../useFontPainting'

beforeEach(() => setActivePinia(createPinia()))

function paintSaved() {
  const storage = new FakeFontStorage()
  storage.saved = { family: 'Fira Code', isInWholeWindow: false }
  const root = document.createElement('div')
  const fonts = new FakeFontLoader()
  const painted = (name: string) => root.style.getPropertyValue(name)
  return { storage, fonts, painted, ...useFontPainting(storage, root, fonts) }
}

test('sets the saved font, and the one of the window only when asked to', async () => {
  const { storage, painted, ready, painting } = paintSaved()
  await ready
  const store = useFontStore()
  expect(store.drawn).toBe('Fira Code')
  expect(painted('--font-terminal')).toMatch(/^"Fira Code", .*monospace$/)
  expect(painted('--font-ui')).toBe('')

  store.change(storage, { isInWholeWindow: true })
  await flushPromises()
  expect(painted('--font-ui')).toMatch(/^"Fira Code", /)
  store.change(storage, { isInWholeWindow: false })
  await flushPromises()
  expect(painted('--font-ui')).toBe('')
  painting.stop()
})

test('waits for the letters, and leaves out a font that was not kept', async () => {
  const { storage, fonts, painted, ready, painting } = paintSaved()
  await ready
  const store = useFontStore()
  let arrive: (faces: FontFace[]) => void = () => {}
  fonts.outcome = new Promise((resolve) => {
    arrive = resolve
  })
  store.change(storage, { family: 'IBM Plex Mono' })
  await flushPromises()
  expect(store.drawn).toBe('Fira Code')

  fonts.outcome = Promise.resolve([])
  store.change(storage, { family: 'Source Code Pro' })
  await flushPromises()
  expect(store.drawn).toBe('Source Code Pro')
  arrive([])
  await flushPromises()
  expect(store.drawn).toBe('Source Code Pro')
  expect(painted('--font-terminal')).toMatch(/^"Source Code Pro", /)
  painting.stop()
})
