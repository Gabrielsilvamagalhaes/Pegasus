import { watch } from 'vue'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useSidebarStore } from '../../stores/window/useSidebarStore'

/**
 * Takes the sidebar off the terminal of a narrow window once the user picked something
 * in it: a tab, a host, or a host to edit.
 *
 * @example useUncoveredTerminal()
 */
export function useUncoveredTerminal(): void {
  const tabs = useTabStore()
  const hosts = useHostStore()
  const sidebar = useSidebarStore()
  watch(
    () => [tabs.selections, hosts.requested, hosts.editing],
    () => sidebar.uncover(),
  )
}
