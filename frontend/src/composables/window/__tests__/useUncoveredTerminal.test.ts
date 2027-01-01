import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope, nextTick } from 'vue'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useSettingsStore } from '../../../stores/settings/useSettingsStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useSidebarStore } from '../../../stores/window/useSidebarStore'
import { useUncoveredTerminal } from '../useUncoveredTerminal'

beforeEach(() => setActivePinia(createPinia()))

function requestFirstHost(): void {
  const [host] = savedHosts()
  if (host) useHostStore().requestConnect(host)
}

test.each<[string, () => void]>([
  ['a new connection', () => useTabStore().showNewConnection()],
  ['a host to edit', () => useHostStore().openEditor(null)],
  ['the settings', () => useSettingsStore().open()],
  ['a host', requestFirstHost],
])('picking %s takes the sidebar off the terminal', async (_, pick) => {
  const scope = effectScope()
  scope.run(useUncoveredTerminal)
  const sidebar = useSidebarStore()
  sidebar.toggle(true)
  await nextTick()
  expect(sidebar.isOver).toBe(true)
  pick()
  await nextTick()
  expect(sidebar.isOver).toBe(false)
  scope.stop()
})
