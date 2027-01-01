import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { type EffectScope, effectScope } from 'vue'
import { FakeShortcutStorage } from '../../../services/shortcuts/__tests__/FakeShortcutStorage'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { useShortcutStore } from '../../../stores/shortcuts/useShortcutStore'
import { useWindowShortcuts } from '../useWindowShortcuts'

let scope: EffectScope
let ran: string[]

beforeEach(() => {
  setActivePinia(createPinia())
  ran = []
  const note = (name: string) => () => ran.push(name)
  scope = effectScope()
  scope.run(() =>
    useWindowShortcuts({
      search: note('search'),
      settings: note('settings'),
      sidebar: note('sidebar'),
      chat: note('chat'),
      docker: note('docker'),
      services: note('services'),
      dictate: note('dictate'),
      newConnection: note('newConnection'),
      closeTab: note('closeTab'),
      nextTab: note('nextTab'),
      previousTab: note('previousTab'),
      moveTabUp: note('moveTabUp'),
      moveTabDown: note('moveTabDown'),
      renameTab: note('renameTab'),
      splitRight: note('splitRight'),
      enlarge: note('enlarge'),
      paneLeft: note('paneLeft'),
      paneRight: note('paneRight'),
      paneUp: note('paneUp'),
      paneDown: note('paneDown'),
    }),
  )
})
afterEach(() => {
  scope.stop()
  document.body.innerHTML = ''
})

/** Presses keys in an element, as the terminal is one, and says whether it got them. */
function reachesTerminal(init: KeyboardEventInit): boolean {
  let reached = false
  const terminal = document.body.appendChild(document.createElement('div'))
  terminal.addEventListener('keydown', () => {
    reached = true
  })
  terminal.dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init }))
  return reached
}

const searchKeys = { key: 'P', ctrlKey: true, shiftKey: true }

test('runs a shortcut and keeps its keys from the terminal', () => {
  expect(reachesTerminal(searchKeys)).toBe(false)
  expect(reachesTerminal({ key: 'PageDown', ctrlKey: true })).toBe(false)
  expect(ran).toEqual(['search', 'nextTab'])
})

test('the keys of the terminals side by side are not for the shell', () => {
  for (const key of ['D', 'Enter', 'ArrowLeft', 'ArrowDown']) {
    expect(reachesTerminal({ ...searchKeys, key })).toBe(false)
  }
  expect(ran).toEqual(['splitRight', 'enlarge', 'paneLeft', 'paneDown'])
})

test.each<KeyboardEventInit>([
  { ...searchKeys, shiftKey: false },
  { ...searchKeys, altKey: true },
  { ...searchKeys, key: 'O' },
  // The terminal takes this one itself.
  { ...searchKeys, key: 'C' },
])('other keys (%o) go to the terminal', (init) => {
  expect(reachesTerminal(init)).toBe(true)
  expect(ran).toEqual([])
})

test('follows what the user changed', () => {
  const slot = { action: 'search', index: 0 } as const
  useShortcutStore().put(new FakeShortcutStorage(), slot, 'F3')
  expect(reachesTerminal(searchKeys)).toBe(true)
  expect(reachesTerminal({ key: 'F3' })).toBe(false)
  expect(ran).toEqual(['search'])
})

test('keys that are held run it once', () => {
  reachesTerminal(searchKeys)
  expect(reachesTerminal({ ...searchKeys, repeat: true })).toBe(false)
  expect(ran).toEqual(['search'])
})

test('an open dialog and a secret being typed go first', () => {
  document.body.innerHTML = '<dialog open></dialog>'
  expect(reachesTerminal(searchKeys)).toBe(false)
  document.body.innerHTML = ''
  useSecretEntryStore().open({ id: 'a', name: '' }, 'tab')
  expect(reachesTerminal(searchKeys)).toBe(false)
  expect(ran).toEqual([])
})

test('while a shortcut is recorded its keys go to the recorder', () => {
  useShortcutStore().isRecording = true
  expect(reachesTerminal(searchKeys)).toBe(true)
  expect(ran).toEqual([])
})

test('nothing listens after its owner is gone', () => {
  scope.stop()
  expect(reachesTerminal(searchKeys)).toBe(true)
  expect(ran).toEqual([])
})
