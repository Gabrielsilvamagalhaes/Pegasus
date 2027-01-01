import type { ChatAgentNumber } from '../../../types/chatagents/chatAgent'
import type { ChatOutcome } from '../../../types/chatoutcome/chatOutcome'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ChatOutcomeService } from '../chatOutcomeService'

/** What the only agent finished on web-1, overridable field by field. */
export function chatOutcome(over: Partial<ChatOutcome> = {}): ChatOutcome {
  return {
    kind: 'finished',
    agent: 1,
    isOneOfSeveral: false,
    title: 'Why is the disk full?',
    hostName: 'web-1',
    failure: null,
    isOnDesktop: false,
    ...over,
  }
}

/** Keeps the setting in memory. `tell` and `want` stand for the events of the backend. */
export class FakeChatOutcomeService implements ChatOutcomeService {
  hasNotices = true
  readonly outcomes = new Set<(outcome: ChatOutcome) => void>()
  readonly wanted = new Set<(agent: ChatAgentNumber) => void>()

  async readNotices(): Promise<boolean> {
    return this.hasNotices
  }

  async saveNotices(isEnabled: boolean): Promise<void> {
    this.hasNotices = isEnabled
  }

  onOutcome(listener: (outcome: ChatOutcome) => void): Unsubscribe {
    this.outcomes.add(listener)
    return () => this.outcomes.delete(listener)
  }

  onWanted(listener: (agent: ChatAgentNumber) => void): Unsubscribe {
    this.wanted.add(listener)
    return () => this.wanted.delete(listener)
  }

  tell(over: Partial<ChatOutcome> = {}): void {
    for (const listener of this.outcomes) listener(chatOutcome(over))
  }

  want(agent: ChatAgentNumber): void {
    for (const listener of this.wanted) listener(agent)
  }
}
