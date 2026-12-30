import { beforeEach, expect, test } from 'vitest'
import { createLocalDictationPreferencesStorage } from '../dictationPreferencesStorage'

beforeEach(() => window.localStorage.clear())

test('starts with the language of the system and the wave', () => {
  const storage = createLocalDictationPreferencesStorage(window.localStorage, 'pt-BR')
  expect(storage.load()).toEqual({ language: 'pt', animation: 'wave' })
})

test('keeps what was chosen', () => {
  const storage = createLocalDictationPreferencesStorage(window.localStorage, 'pt-BR')
  storage.save({ language: 'es', animation: 'bars' })
  const later = createLocalDictationPreferencesStorage(window.localStorage, 'en-US')
  expect(later.load()).toEqual({ language: 'es', animation: 'bars' })
})

test('takes the usual ones for what cannot be read', () => {
  const key = 'pegasus.dictation.preferences'
  window.localStorage.setItem(key, '{"language":7,"animation":"ripples"}')
  const storage = createLocalDictationPreferencesStorage(window.localStorage, 'fr')
  expect(storage.load()).toEqual({ language: 'fr', animation: 'wave' })
})
