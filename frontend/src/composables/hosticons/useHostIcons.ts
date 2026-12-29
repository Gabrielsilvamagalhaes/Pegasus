import { onScopeDispose, watch } from 'vue'
import type { HostIconService } from '../../services/hosticons/hostIconService'
import { useHostIconStore } from '../../stores/hosticons/useHostIconStore'
import { useHostStore } from '../../stores/hosts/useHostStore'

/**
 * Keeps the icons in step with the list of hosts and with what the servers say. A host
 * that moved to another address loses the icon of the server it had.
 *
 * @example useHostIcons(injectRequired(hostIconServiceKey))
 */
export function useHostIcons(service: HostIconService): void {
  const icons = useHostIconStore()
  const hosts = useHostStore()
  watch(
    () => hosts.hosts,
    () => icons.load(service),
    { immediate: true },
  )
  onScopeDispose(service.onChanged(() => icons.load(service)))
}
