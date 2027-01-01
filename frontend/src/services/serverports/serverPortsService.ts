import type { InjectionKey } from 'vue'
import type { OpenPort, ServerPort } from '../../types/serverports/serverPort'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * Reads the ports of the server of a session and opens them on this computer. Every call
 * rejects with an error that `readCallFailure` understands.
 */
export interface ServerPortsService {
  /** What listens on the server, by number. */
  listening(id: TerminalSessionId): Promise<ServerPort[]>
  /** What is open of the server, also through other sessions. */
  opened(id: TerminalSessionId): Promise<OpenPort[]>
  /** Opens a port once it answers. An open one keeps its number. */
  open(id: TerminalSessionId, port: ServerPort): Promise<OpenPort>
  close(id: OpenPort['id']): Promise<void>
  /** Called when a port opened or closed: `opened` has another answer. */
  onChanged(listener: () => void): Unsubscribe
}

/**
 * Injects the service.
 *
 * @example const service = inject(serverPortsServiceKey, null)
 */
export const serverPortsServiceKey: InjectionKey<ServerPortsService> = Symbol('ServerPortsService')
