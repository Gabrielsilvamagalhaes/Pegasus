import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostTrialService } from '../../services/hosttrial/hostTrialService'
import type { HostCandidate } from '../../types/hosttrial/hostTrial'

/** What is known of the host as the form has it. */
export type HostTrialState = 'untried' | 'trying' | 'passed' | 'failed'

/** The test of the connection in the host form. */
export interface HostTrial {
  state: Ref<HostTrialState>
  failure: ShallowRef<CallFailure | null>
  start(): Promise<void>
  /** Is for when the form changed: what was found out is not about it anymore. */
  forget(): void
}

/**
 * Tests the host that the form has right now. `candidate` may throw what
 * `readCallFailure` reads, for a form that cannot be tried. Leaving the form
 * stops the test.
 *
 * @example const trial = useHostTrial(service, form.candidate); await trial.start()
 */
export function useHostTrial(service: HostTrialService, candidate: () => HostCandidate): HostTrial {
  const state = ref<HostTrialState>('untried')
  const failure = shallowRef<CallFailure | null>(null)
  let running: AbortController | null = null

  function forget(): void {
    running?.abort()
    running = null
    state.value = 'untried'
    failure.value = null
  }

  async function start(): Promise<void> {
    forget()
    const trial = new AbortController()
    running = trial
    state.value = 'trying'
    let found: CallFailure | null = null
    try {
      await service.try(candidate(), trial.signal)
    } catch (error) {
      found = readCallFailure(error)
    }
    // The form changed or tried again meanwhile.
    if (running !== trial) return
    failure.value = found
    state.value = found ? 'failed' : 'passed'
  }

  onScopeDispose(forget)
  return { state, failure, start, forget }
}
