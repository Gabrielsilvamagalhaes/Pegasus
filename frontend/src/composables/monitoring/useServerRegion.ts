import { type ShallowRef, shallowRef, watch } from 'vue'
import type { MonitoringService } from '../../services/monitoring/monitoringService'
import type { ServerRegion } from '../../types/monitoring/monitoring'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/**
 * Finds where a server is hosted, once for each session that `sessionId` names. What was
 * found stays when the session ends. It is null until then, and where asking failed: the
 * readings of the server say why.
 *
 * @example const region = useServerRegion(service, () => session.value)
 */
export function useServerRegion(
  service: MonitoringService,
  sessionId: () => TerminalSessionId | null,
): ShallowRef<ServerRegion | null> {
  const region = shallowRef<ServerRegion | null>(null)

  watch(
    sessionId,
    async (id, _before, onCleanup) => {
      let isCurrent = true
      onCleanup(() => {
        isCurrent = false
      })
      if (!id) return
      const found = await service.readRegion(id).catch(() => null)
      if (isCurrent && found) region.value = found
    },
    { immediate: true },
  )
  return region
}
