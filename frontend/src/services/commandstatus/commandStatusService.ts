import type { InjectionKey } from 'vue'
import type { WaitingCommand } from '../../types/commandstatus/waitingCommand'
import type { Unsubscribe } from '../terminal/terminalService'

/** Which commands of the agent may be waiting for input. */
export interface CommandStatusService {
  /** The sessions whose command may be waiting right now. */
  listWaiting(): Promise<WaitingCommand[]>
  onChanged(listener: (changed: WaitingCommand) => void): Unsubscribe
}

/**
 * Injects the command status service.
 *
 * @example const service = injectRequired(commandStatusServiceKey)
 */
export const commandStatusServiceKey: InjectionKey<CommandStatusService> =
  Symbol('CommandStatusService')
