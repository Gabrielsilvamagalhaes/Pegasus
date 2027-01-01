import { expect, test } from 'vitest'
import type { ShortcutAction } from '../../../types/shortcuts/shortcut'
import { defaultShortcuts, isWindowShortcut, shortcutActions } from '../defaultShortcuts'
import { type ShortcutVerdict, verdictOf, weightOf } from '../shortcutVerdict'

test.each<[ShortcutAction, number, string, ShortcutVerdict, string]>([
  ['chat', 0, 'Ctrl+Shift+Y', { kind: 'free' }, 'good'],
  ['chat', 0, 'F5', { kind: 'free' }, 'good'],
  ['chat', 0, 'Alt+Left', { kind: 'free' }, 'good'],
  ['copy', 0, 'Ctrl+Shift+C', { kind: 'unchanged' }, 'good'],
  ['paste', 1, 'Shift+Insert', { kind: 'unchanged' }, 'good'],
  ['copy', 1, 'Ctrl+Shift+C', { kind: 'repeated' }, 'refused'],
  ['chat', 0, 'Ctrl+Shift+P', { kind: 'taken', owner: 'search', isOnlyOne: true }, 'warning'],
  ['chat', 0, 'Ctrl+Insert', { kind: 'taken', owner: 'copy', isOnlyOne: false }, 'warning'],
  ['chat', 0, 'Ctrl+R', { kind: 'forShell' }, 'warning'],
  ['saveFile', 1, 'Ctrl+R', { kind: 'free' }, 'good'],
  ['copy', 0, 'Ctrl+C', { kind: 'stopsCommand' }, 'refused'],
  ['paste', 0, 'Ctrl+V', { kind: 'ofTerminal' }, 'refused'],
  ['chat', 0, 'A', { kind: 'forTyping' }, 'refused'],
  ['chat', 0, 'Shift+Tab', { kind: 'forTyping' }, 'refused'],
  ['takeSuggestion', 0, 'End', { kind: 'free' }, 'good'],
])('%s in slot %i with %s', (action, index, combination, verdict, weight) => {
  const judged = verdictOf(defaultShortcuts, { action, index }, combination)
  expect(judged).toEqual(verdict)
  expect(weightOf(judged)).toBe(weight)
})

test('no two actions come with the same keys', () => {
  const all = shortcutActions.flatMap((action) => defaultShortcuts[action])
  expect(new Set(all).size).toBe(all.length)
})

test('only the actions of the window, its tabs and its splits work everywhere', () => {
  expect(shortcutActions.filter(isWindowShortcut)).toEqual([
    'search',
    'settings',
    'sidebar',
    'chat',
    'docker',
    'services',
    'dictate',
    'newConnection',
    'closeTab',
    'nextTab',
    'previousTab',
    'moveTabUp',
    'moveTabDown',
    'renameTab',
    'splitRight',
    'enlarge',
    'paneLeft',
    'paneRight',
    'paneUp',
    'paneDown',
  ])
})
