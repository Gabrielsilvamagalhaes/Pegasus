import { computed, ref, watch } from 'vue'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { HostId } from '../../types/hosts/host'
import { useTerminalConnection } from '../terminal/useTerminalConnection'

/** Where the PTY starts. The terminal sends its real size as soon as it is drawn. */
const initialSize = { columns: 80, rows: 24 }

/**
 * The session opened from the host list. The host the user clicked waits in
 * the store until its password is typed, or until the live session ends.
 *
 * @example const { requested, connectWith } = useHostSession(terminalService)
 */
export function useHostSession(service: TerminalService) {
  const store = useHostStore()
  const connection = useTerminalConnection(service)
  const requested = computed(() => store.requested)
  const failedHost = ref<HostId | null>(null)
  const failure = computed(() =>
    requested.value?.id === failedHost.value ? connection.failure.value : null,
  )

  watch(requested, () => {
    failedHost.value = null
    if (connection.session.value?.endReason) connection.startOver()
  })

  /** The password goes straight to the service and is not kept. */
  async function connectWith(password: string): Promise<void> {
    const host = requested.value
    if (!host) return
    const { id, address, port, user } = host
    await connection.connect({ address, port, user, password, size: initialSize })
    if (connection.failure.value) failedHost.value = id
    else if (requested.value?.id === id) store.dismissRequest()
  }

  return { ...connection, requested, failure, connectWith, cancel: store.dismissRequest }
}
