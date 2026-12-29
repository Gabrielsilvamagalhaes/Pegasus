import type { HostCandidate } from '../../../types/hosttrial/hostTrial'
import type { HostTrialService } from '../hostTrialService'

/** Remembers what was tried. Set `error` to refuse it, or `answer` to make it wait. */
export class FakeHostTrialService implements HostTrialService {
  tried: HostCandidate[] = []
  signals: AbortSignal[] = []
  error: Error | null = null
  answer: Promise<void> = Promise.resolve()

  async try(candidate: HostCandidate, signal: AbortSignal): Promise<void> {
    this.tried.push(candidate)
    this.signals.push(signal)
    await this.answer
    if (this.error) throw this.error
  }
}
