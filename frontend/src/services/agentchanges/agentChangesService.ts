import type { InjectionKey } from 'vue'
import type {
  AgentChange,
  BatchOutcome,
  ChangedSince,
  TurnDirection,
} from '../../types/agentchanges/agentChange'
import type { FileComparison } from '../../types/linediff/lineDiff'
import type { Unsubscribe } from '../terminal/terminalService'

/**
 * What agents changed in files, and the way to undo it. Every call rejects with an error
 * that `readCallFailure` understands.
 */
export interface AgentChangesService {
  /** The changes of the last days, newest first. */
  list(): Promise<AgentChange[]>
  /** What a change did to its file. */
  difference(id: number): Promise<FileComparison>
  /**
   * Undoes a change, or makes it again. Resolves with null once that is done. When somebody
   * changed the file since, nothing is done and it resolves with what was found, unless
   * `seen` is the version that the user agreed to lose. It is empty at first.
   */
  turn(direction: TurnDirection, id: number, seen: string): Promise<ChangedSince | null>
  /** Undoes or redoes each file of a copied folder that nobody changed since. */
  turnBatch(direction: TurnDirection, batch: string): Promise<BatchOutcome>
  /** Forgets every change with its versions. The files on the servers stay. */
  deleteAll(): Promise<void>
  onChanged(listener: () => void): Unsubscribe
}

/**
 * Injects the agent changes service.
 *
 * @example const service = inject(agentChangesServiceKey, null)
 */
export const agentChangesServiceKey: InjectionKey<AgentChangesService> =
  Symbol('AgentChangesService')
