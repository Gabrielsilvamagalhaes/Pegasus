import type { InjectionKey } from 'vue'
import type { TerminalControl } from '../../types/takeover/terminalControl'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * Who controls the terminals of the agent. The user takes one by typing in it,
 * which the backend notices, so there is no call for that. Calls reject with an
 * error `readCallFailure` understands.
 */
export interface TakeoverService {
  /** The live terminals an agent opened. */
  listControls(): Promise<TerminalControl[]>
  onChanged(listener: (control: TerminalControl) => void): Unsubscribe
  /** Returns the terminal to the agent. Only a gesture of the user may cause it. */
  handBack(id: TerminalSessionId): Promise<void>
}

/**
 * Injects the takeover service.
 *
 * @example const service = injectRequired(takeoverServiceKey)
 */
export const takeoverServiceKey: InjectionKey<TakeoverService> = Symbol('TakeoverService')
