import { beforeEach, expect, test } from 'vitest'
import { createLocalFontStorage, defaultFont } from '../fontStorage'

beforeEach(() => localStorage.clear())

test('keeps what was chosen', () => {
  const chosen = { family: 'IBM Plex Mono', isInWholeWindow: true } as const
  createLocalFontStorage(localStorage).save(chosen)
  expect(createLocalFontStorage(localStorage).load()).toEqual(chosen)
})

test('what is missing or wrong is as it comes', () => {
  const storage = createLocalFontStorage(localStorage)
  expect(storage.load()).toEqual(defaultFont)
  localStorage.setItem('pegasus.font', '{"family":"Comic Sans","isInWholeWindow":"yes"}')
  expect(storage.load()).toEqual(defaultFont)
})
