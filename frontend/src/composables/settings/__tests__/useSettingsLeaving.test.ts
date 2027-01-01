import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope, nextTick } from 'vue'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useSettingsStore } from '../../../stores/settings/useSettingsStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useSettingsLeaving } from '../useSettingsLeaving'

beforeEach(() => setActivePinia(createPinia()))

function requestFirstHost(): void {
  const [host] = savedHosts()
  if (host) useHostStore().requestConnect(host)
}

test.each<[string, () => void]>([
  ['a new connection', () => useTabStore().showNewConnection()],
  ['a host to edit', () => useHostStore().openEditor(null)],
  ['a host', requestFirstHost],
])('picking %s closes the settings', async (_, pick) => {
  const scope = effectScope()
  scope.run(useSettingsLeaving)
  useSettingsStore().open()
  await nextTick()
  expect(useSettingsStore().isOpen).toBe(true)
  pick()
  await nextTick()
  expect(useSettingsStore().isOpen).toBe(false)
  scope.stop()
})
