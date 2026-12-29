import { beforeEach, expect, test } from 'vitest'
import { createLocalShortcutStorage } from '../shortcutStorage'

beforeEach(() => localStorage.clear())

test('keeps what was changed', () => {
  createLocalShortcutStorage(localStorage).save({ chat: ['Ctrl+Shift+Y'], search: [] })
  expect(createLocalShortcutStorage(localStorage).load()).toEqual({
    chat: ['Ctrl+Shift+Y'],
    search: [],
  })
})

test.each([
  ['nothing', null],
  ['text that is no JSON', '{'],
  ['a list', '["Ctrl+A"]'],
  ['unknown actions and wrong lists', '{"fly":["Ctrl+A"],"chat":"Ctrl+A","copy":[1],"paste":[""]}'],
])('%s counts as no change', (_, saved) => {
  if (saved !== null) localStorage.setItem('pegasus.shortcuts', saved)
  expect(createLocalShortcutStorage(localStorage).load()).toEqual({})
})
