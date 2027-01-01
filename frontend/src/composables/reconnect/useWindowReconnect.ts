import { inject, provide } from 'vue'
import { autoReconnectStorageKey } from '../../services/reconnect/autoReconnectStorage'
import { networkStatusKey } from '../../services/reconnect/networkStatus'
import { reconnectServiceKey } from '../../services/reconnect/reconnectService'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useAutoReconnectStore } from '../../stores/reconnect/useAutoReconnectStore'
import { autoReconnectKey, useAutoReconnect } from './useAutoReconnect'

/**
 * Takes care of the lost connections of the window, for the components below the one that
 * calls it. A window built without one of the services leaves them to the user.
 *
 * @example useWindowReconnect(injectRequired(terminalServiceKey))
 */
export function useWindowReconnect(terminal: TerminalService): void {
  const reconnects = inject(reconnectServiceKey, null)
  const network = inject(networkStatusKey, null)
  const storage = inject(autoReconnectStorageKey, null)
  if (!reconnects || !network || !storage) return
  useAutoReconnectStore().load(storage)
  provide(autoReconnectKey, useAutoReconnect({ terminal, reconnects, network }))
}
