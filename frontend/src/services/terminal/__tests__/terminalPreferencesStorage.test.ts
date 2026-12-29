import { beforeEach, expect, test } from 'vitest'
import {
  createLocalTerminalPreferencesStorage,
  defaultTerminalPreferences,
} from '../terminalPreferencesStorage'

beforeEach(() => localStorage.clear())

test('keeps what was chosen', () => {
  const chosen = { cursorShape: 'line', isCursorBlinking: false, copiesSelection: true } as const
  createLocalTerminalPreferencesStorage(localStorage).save(chosen)
  expect(createLocalTerminalPreferencesStorage(localStorage).load()).toEqual(chosen)
})

test('what is missing or wrong is as it comes', () => {
  const storage = createLocalTerminalPreferencesStorage(localStorage)
  expect(storage.load()).toEqual(defaultTerminalPreferences)
  const wrong = { cursorShape: 'star', isCursorBlinking: 'no', copiesSelection: true }
  localStorage.setItem('pegasus.terminal.preferences', JSON.stringify(wrong))
  expect(storage.load()).toEqual({ ...defaultTerminalPreferences, copiesSelection: true })
})
