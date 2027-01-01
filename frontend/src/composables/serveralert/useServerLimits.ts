import { onScopeDispose, type ShallowRef, shallowRef, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ServerAlertService } from '../../services/serveralert/serverAlertService'
import type { AlertLimit, AlertMetric, ServerLimits } from '../../types/serveralert/serverAlert'
import type { TerminalTarget } from '../../types/terminal/terminal'

/** The limits of a server as its view shows and changes them. */
export interface ServerLimitsEditing {
  /** Null until they are known. */
  limits: ShallowRef<ServerLimits | null>
  /** Why the last change was not saved. */
  failure: ShallowRef<CallFailure | null>
  /** Changes one limit, of this server or of every server, whichever it follows. */
  setLimit(metric: AlertMetric, limit: AlertLimit): Promise<void>
  /** Gives the server limits of its own, the same at first, or takes them back. */
  setOwn(isOwn: boolean): Promise<void>
}

/**
 * Reads the limits of a server, again whenever they change, and saves a change at once.
 * Without the service they are never known.
 *
 * @example const { limits, setLimit } = useServerLimits(service, () => props.server)
 */
export function useServerLimits(
  service: ServerAlertService | null,
  server: () => TerminalTarget,
): ServerLimitsEditing {
  const limits = shallowRef<ServerLimits | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  // An older answer that comes late counts no more.
  let round = 0

  async function read(): Promise<void> {
    round += 1
    const asked = round
    try {
      const found = (await service?.limitsOf(server())) ?? null
      if (asked === round) limits.value = found
    } catch (error) {
      if (asked === round) failure.value = readCallFailure(error)
    }
  }

  /** Shows the change before it is saved, so that the next one starts from it. */
  async function change(next: ServerLimits, save: () => Promise<void>): Promise<void> {
    failure.value = null
    limits.value = next
    try {
      await save()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
    await read()
  }

  if (service) onScopeDispose(service.onChanged(() => void read()))
  watch(server, () => void read(), { immediate: true })
  return {
    limits,
    failure,
    setLimit: async (metric, limit) => {
      if (!service || !limits.value) return
      const next = { ...limits.value, [metric]: limit }
      await change(next, () =>
        next.isOwn ? service.saveOwn(server(), next) : service.saveShared(next),
      )
    },
    setOwn: async (isOwn) => {
      if (!service || !limits.value) return
      const next = { ...limits.value, isOwn }
      await change(next, () =>
        isOwn ? service.saveOwn(server(), next) : service.useShared(server()),
      )
    },
  }
}
