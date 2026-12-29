import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeThemeStorage } from '../../../services/themes/__tests__/FakeThemeStorage'
import { ownTheme } from '../../../services/themes/__tests__/ownThemeFixture'
import { useThemeStore } from '../useThemeStore'

beforeEach(() => setActivePinia(createPinia()))

function storeWithOwn() {
  const storage = new FakeThemeStorage()
  storage.saved = { chosen: 'own-1', own: [ownTheme(), ownTheme({ id: 'own-2' })] }
  const store = useThemeStore()
  store.load(storage)
  return { store, storage }
}

test('keeps the theme that is chosen', () => {
  const storage = new FakeThemeStorage()
  const store = useThemeStore()
  expect(store.shown.id).toBe('pegasus')
  store.choose(storage, 'nord')
  expect(store.shown.id).toBe('nord')
  expect(storage.saved.chosen).toBe('nord')
})

test('shows the one of Pegasus when the chosen one is gone', () => {
  const { store, storage } = storeWithOwn()
  store.choose(storage, 'a-theme-of-another-version')
  expect(store.chosen.id).toBe('pegasus')
})

test('edits a copy of a theme that comes with Pegasus', () => {
  const storage = new FakeThemeStorage()
  const store = useThemeStore()
  store.choose(storage, 'nord')
  store.edit('My Nord')
  expect(store.draft).toMatchObject({ name: 'My Nord', window: store.chosen.window })
  expect(store.draft?.id).not.toBe('nord')
  store.change({ name: 'Fjord' })
  expect(store.shown.name).toBe('Fjord')
  expect(storage.saved.own).toEqual([])
  store.save(storage)
  expect(store.draft).toBeNull()
  expect(store.chosen.name).toBe('Fjord')
  expect(storage.saved).toEqual({ chosen: store.chosen.id, own: [store.chosen] })
})

test('an edited theme of the user stays in its place', () => {
  const { store, storage } = storeWithOwn()
  store.edit('not used')
  store.change({ name: 'Renamed' })
  store.save(storage)
  expect(storage.saved.own.map(({ id, name }) => [id, name])).toEqual([
    ['own-1', 'Renamed'],
    ['own-2', 'Mine'],
  ])
})

test('goes back to what was chosen when the changes are discarded', () => {
  const { store } = storeWithOwn()
  store.edit('not used')
  store.change({ name: 'Renamed' })
  store.discard()
  expect(store.shown.name).toBe('Mine')
})

test('deletes the edited theme and uses the one of Pegasus', () => {
  const { store, storage } = storeWithOwn()
  store.edit('not used')
  store.remove(storage)
  expect(store.shown.id).toBe('pegasus')
  expect(storage.saved.own.map(({ id }) => id)).toEqual(['own-2'])
})
