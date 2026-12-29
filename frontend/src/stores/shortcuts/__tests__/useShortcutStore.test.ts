import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeShortcutStorage } from '../../../services/shortcuts/__tests__/FakeShortcutStorage'
import { defaultShortcuts } from '../../../services/shortcuts/defaultShortcuts'
import { useShortcutStore } from '../useShortcutStore'

let storage: FakeShortcutStorage

beforeEach(() => {
  setActivePinia(createPinia())
  storage = new FakeShortcutStorage()
})

const press = (key: string, held: Partial<KeyboardEvent> = {}) => {
  const none = { ctrlKey: false, shiftKey: false, altKey: false, metaKey: false }
  return useShortcutStore().actionOf({ ...none, ...held, key })
}
const ctrlShift = { ctrlKey: true, shiftKey: true }

test('knows the action of the keys, and leaves the rest to the shell', () => {
  expect(press('P', ctrlShift)).toBe('search')
  expect(press('c', { ctrlKey: true })).toBeNull()
  expect(press('Shift', { shiftKey: true })).toBeNull()
})

test('keys given to an action leave the one that had them', () => {
  const store = useShortcutStore()
  store.put(storage, { action: 'chat', index: 0 }, 'Ctrl+Shift+P')
  expect(press('P', ctrlShift)).toBe('chat')
  expect(store.bindings.search).toEqual([])
  expect(storage.saved).toEqual({ search: [], chat: ['Ctrl+Shift+P'] })
  expect([store.isChanged('search'), store.isChanged('copy')]).toEqual([true, false])
})

test('replaces, adds and removes one of several', () => {
  const store = useShortcutStore()
  store.put(storage, { action: 'copy', index: 0 }, 'Alt+C')
  store.put(storage, { action: 'copy', index: 2 }, 'F6')
  expect(store.bindings.copy).toEqual(['Alt+C', 'Ctrl+Insert', 'F6'])
  store.remove(storage, { action: 'copy', index: 1 })
  expect(store.bindings.copy).toEqual(['Alt+C', 'F6'])
})

test('restoring takes the keys back from the action that got them', () => {
  const store = useShortcutStore()
  store.put(storage, { action: 'chat', index: 0 }, 'Ctrl+Shift+P')
  store.restore(storage, 'search')
  expect([store.bindings.search, store.bindings.chat]).toEqual([['Ctrl+Shift+P'], []])
  expect(storage.saved).toEqual({})
  store.put(storage, { action: 'docker', index: 0 }, 'F7')
  store.restoreAll(storage)
  expect(store.bindings).toEqual(defaultShortcuts)
})

test('what was saved goes before a default that has the same keys', () => {
  storage.saved = { chat: ['Ctrl+Shift+T'] }
  const store = useShortcutStore()
  store.load(storage)
  expect([store.bindings.chat, store.bindings.newConnection]).toEqual([['Ctrl+Shift+T'], []])
})
