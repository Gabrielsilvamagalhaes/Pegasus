import { watch } from 'vue'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import { useTabStore } from '../../stores/tabs/useTabStore'

/**
 * Closes the settings when the user picks something that they would cover: a tab, a new
 * connection, a host, or a host to edit. Nothing in them waits to be saved.
 *
 * @example useSettingsLeaving()
 */
export function useSettingsLeaving(): void {
  const tabs = useTabStore()
  const hosts = useHostStore()
  const settings = useSettingsStore()
  watch(
    () => [tabs.selections, hosts.requested, hosts.editing],
    // What goes away by itself covers nothing.
    ([selections, requested, editing], [before]) => {
      if (selections !== before || requested || editing) settings.close()
    },
  )
}
