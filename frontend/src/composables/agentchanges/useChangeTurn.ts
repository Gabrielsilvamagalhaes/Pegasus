import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { AgentChange, ChangedSince, TurnDirection } from '../../types/agentchanges/agentChange'

/** An undo or a redo that did not end well. */
interface HeldTurn {
  change: AgentChange
  direction: TurnDirection
}

/** One that waits for the user, because somebody changed the file since. */
export interface TurnQuestion extends HeldTurn {
  found: ChangedSince
}

/** One that failed. */
export interface TurnFailure extends HeldTurn {
  failure: CallFailure
}

/** Undo and redo of one change at a time. */
export interface ChangeTurn {
  isBusy: Ref<boolean>
  question: Readonly<ShallowRef<TurnQuestion | null>>
  failed: Readonly<ShallowRef<TurnFailure | null>>
  /** Undoes the change, or redoes it when it is undone. */
  turn(change: AgentChange): Promise<void>
  /** Goes on although the change in the question is lost. */
  confirm(): Promise<void>
  dismiss(): void
}

/**
 * Undoes and redoes what agents changed, and asks before the change of somebody else is
 * lost.
 *
 * @example const { turn, question } = useChangeTurn(service)
 */
export function useChangeTurn(service: AgentChangesService): ChangeTurn {
  const isBusy = ref(false)
  const question = shallowRef<TurnQuestion | null>(null)
  const failed = shallowRef<TurnFailure | null>(null)
  function dismiss(): void {
    question.value = null
    failed.value = null
  }
  async function run(held: HeldTurn, seen: string): Promise<void> {
    if (isBusy.value) return
    isBusy.value = true
    try {
      const found = await service.turn(held.direction, held.change.id, seen)
      dismiss()
      if (found) question.value = { ...held, found }
    } catch (error) {
      dismiss()
      failed.value = { ...held, failure: readCallFailure(error) }
    } finally {
      isBusy.value = false
    }
  }
  return {
    isBusy,
    question,
    failed,
    turn: (change) => run({ change, direction: change.undone ? 'redo' : 'undo' }, ''),
    confirm: async () => {
      if (question.value) await run(question.value, question.value.found.version)
    },
    dismiss,
  }
}
