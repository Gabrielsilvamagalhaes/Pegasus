import { onScopeDispose, type ShallowRef, shallowRef } from 'vue'
import type { ServerAlertService } from '../../services/serveralert/serverAlertService'
import type { ServerAlert } from '../../types/serveralert/serverAlert'
import type { TerminalTarget } from '../../types/terminal/terminal'
import { isSameServer } from '../monitoring/connectedServers'

/**
 * What is above its limit on the connected servers, now and as it changes. A window
 * without the service has none.
 *
 * @example const alerts = useServerAlerts(inject(serverAlertServiceKey, null))
 */
export function useServerAlerts(
  service: ServerAlertService | null,
): Readonly<ShallowRef<ServerAlert[]>> {
  const alerts = shallowRef<ServerAlert[]>([])
  if (!service) return alerts
  // An older answer that comes late counts no more.
  let round = 0
  async function read(from: ServerAlertService): Promise<void> {
    round += 1
    const asked = round
    try {
      const found = await from.list()
      if (asked === round) alerts.value = found
    } catch (error) {
      console.info(JSON.stringify({ event: 'server_alerts_failed', reason: String(error) }))
    }
  }
  onScopeDispose(service.onChanged(() => void read(service)))
  void read(service)
  return alerts
}

/**
 * The alerts of one server.
 *
 * @example const own = computed(() => alertsOfServer(alerts.value, props.server))
 */
export function alertsOfServer(
  alerts: readonly ServerAlert[],
  server: TerminalTarget,
): ServerAlert[] {
  return alerts.filter((alert) => isSameServer(alert.server, server))
}
