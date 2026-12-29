import { expect, test } from 'vitest'
import { shortcutActions } from '../../shortcuts/defaultShortcuts'
import { terminalShortcutOf } from '../terminalShortcuts'

test('a terminal carries out its own shortcuts and no other', () => {
  expect(shortcutActions.filter((action) => terminalShortcutOf(action))).toEqual([
    'copy',
    'paste',
    'fontLarger',
    'fontSmaller',
    'fontReset',
  ])
  expect(terminalShortcutOf(null)).toBeNull()
})
