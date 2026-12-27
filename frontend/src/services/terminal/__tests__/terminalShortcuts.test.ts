import { expect, test } from 'vitest'
import { terminalShortcutOf } from '../terminalShortcuts'

const none = { ctrlKey: false, shiftKey: false, altKey: false, metaKey: false }
const ctrl = { ...none, ctrlKey: true }
const ctrlShift = { ...ctrl, shiftKey: true }

test.each([
  [{ ...ctrlShift, key: 'C' }, 'copy'],
  [{ ...ctrlShift, key: 'V' }, 'paste'],
  [{ ...ctrl, key: 'Insert' }, 'copy'],
  [{ ...none, shiftKey: true, key: 'Insert' }, 'paste'],
  [{ ...ctrl, key: '=' }, 'fontLarger'],
  [{ ...ctrlShift, key: '+' }, 'fontLarger'],
  [{ ...ctrl, key: '-' }, 'fontSmaller'],
  [{ ...ctrl, key: '0' }, 'fontReset'],
  [{ ...ctrl, key: 'c' }, null],
  [{ ...ctrl, key: 'v' }, null],
  [{ ...ctrlShift, key: '_' }, null],
  [{ ...ctrlShift, altKey: true, key: 'C' }, null],
  [{ ...none, key: 'Insert' }, null],
])('reads %o as %s', (keys, shortcut) => {
  expect(terminalShortcutOf(keys)).toBe(shortcut)
})
