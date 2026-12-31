import { type Ref, ref, type ShallowRef, shallowRef, watch } from 'vue'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { BatchOutcome, TurnDirection } from '../../types/agentchanges/agentChange'

/** Undo and redo of one folder. */
export interface FolderTurn {
  /** What runs, or null. */
  running: Ref<TurnDirection | null>
  /** What became of the last one, until another folder is shown. */
  outcome: Readonly<ShallowRef<BatchOutcome | null>>
  failure: Readonly<ShallowRef<CallFailure | null>>
  turn(direction: TurnDirection): Promise<void>
}

/**
 * Undoes and redoes the folder that is shown. Files that somebody changed since are left as
 * they are, and named in the outcome.
 *
 * @example const { turn, outcome } = useFolderTurn(service, () => props.folder.batch)
 */
export function useFolderTurn(service: AgentChangesService, batch: () => string): FolderTurn {
  const running = ref<TurnDirection | null>(null)
  const outcome = shallowRef<BatchOutcome | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  function forget(): void {
    outcome.value = null
    failure.value = null
  }
  watch(batch, forget)
  async function turn(direction: TurnDirection): Promise<void> {
    if (running.value) return
    const turned = batch()
    running.value = direction
    forget()
    try {
      const found = await service.turnBatch(direction, turned)
      if (batch() === turned) outcome.value = found
    } catch (error) {
      if (batch() === turned) failure.value = readCallFailure(error)
    } finally {
      running.value = null
    }
  }
  return { running, outcome, failure, turn }
}
