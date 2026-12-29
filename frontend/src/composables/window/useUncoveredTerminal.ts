import { watch } from 'vue'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useSidebarStore } from '../../stores/window/useSidebarStore'

/**
 * Takes the sidebar off the terminal of a narrow window once the user picked something
 * in it: a tab, a host, a host to edit, or the settings.
 *
 * @example useUncoveredTerminal()
 */
export function useUncoveredTerminal(): void {
  const tabs = useTabStore()
  const hosts = useHostStore()
  const settings = useSettingsStore()
  const sidebar = useSidebarStore()
  watch(
    () => [tabs.selections, hosts.requested, hosts.editing, settings.isOpen],
    () => sidebar.uncover(),
  )
}
