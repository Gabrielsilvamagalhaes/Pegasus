import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalPreferencesStorage } from '../../../services/terminal/__tests__/FakeTerminalPreferencesStorage'
import { defaultTerminalPreferences } from '../../../services/terminal/terminalPreferencesStorage'
import { useTerminalPreferencesStore } from '../useTerminalPreferencesStore'

beforeEach(() => setActivePinia(createPinia()))

test('changes one preference, keeps the others and remembers all', () => {
  const storage = new FakeTerminalPreferencesStorage()
  const store = useTerminalPreferencesStore()
  store.change(storage, { cursorShape: 'underline' })
  const changed = { ...defaultTerminalPreferences, cursorShape: 'underline' }
  expect([store.chosen, storage.saved]).toEqual([changed, changed])
  setActivePinia(createPinia())
  useTerminalPreferencesStore().load(storage)
  expect(useTerminalPreferencesStore().chosen).toEqual(changed)
})
