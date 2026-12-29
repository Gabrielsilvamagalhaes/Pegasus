import type { HostCandidate } from '../../types/hosttrial/hostTrial'
import type { HostTrialService } from './hostTrialService'

/** A call that Wails can stop. */
interface CancellableTrial extends PromiseLike<void> {
  cancel(): void | PromiseLike<void>
}

/** A candidate as Go reads it, where a host that was not saved has an empty ID. */
export type SentHostCandidate = Omit<HostCandidate, 'id' | 'authentication'> & {
  id: string
  // The method is a plain string here: the generated function takes a TS enum,
  // which a string literal type would not match.
  authentication: { method: string; keyPath: string }
}

/** The functions of HostTrialService in internal/app. */
export interface HostTrialBindings {
  TryHost(candidate: SentHostCandidate): CancellableTrial
}

/**
 * Creates the HostTrialService that talks to the Go backend.
 *
 * @example createWailsHostTrialService(hostTrialBindings)
 */
export function createWailsHostTrialService(bindings: HostTrialBindings): HostTrialService {
  return {
    try: async (candidate, signal) => {
      const call = bindings.TryHost({ ...candidate, id: candidate.id ?? '' })
      signal.addEventListener('abort', () => void call.cancel(), { once: true })
      await call
    },
  }
}
