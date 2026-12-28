import type {
  AttachQuestion,
  OfferedTab,
  ShareAgent,
  ShareAgentId,
} from '../../../types/share/share'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { ShareService } from '../shareService'

/** An agent that connected at noon, overridable field by field. */
export function shareAgent(id: ShareAgentId, over: Partial<ShareAgent> = {}): ShareAgent {
  return { id, connectedAt: Date.UTC(2026, 11, 27, 12), sessions: 0, ...over }
}

/** The request of `agent` for one of `tabs`, in which no command runs. */
export function attachQuestion(
  tabs: TerminalSessionId[],
  agent: ShareAgent = shareAgent('ASKINGAGENT'),
): AttachQuestion {
  return { agent, tabs: tabs.map((id): OfferedTab => ({ id, isBusy: false })) }
}

/**
 * Records what the user does as "share <tab> with <agent>" and "stop <tab>". Set
 * `error` to make every call reject with it, and `looking` to hold back what the next
 * looks at `question` found until it resolves.
 */
export class FakeShareService implements ShareService {
  error: Error | null = null
  looking: Promise<void> = Promise.resolve()
  readonly calls: string[] = []

  constructor(
    public agents: ShareAgent[] = [shareAgent('agent-a')],
    public question: AttachQuestion = attachQuestion([]),
  ) {}

  async listAgents(): Promise<ShareAgent[]> {
    if (this.error) throw this.error
    return this.agents
  }

  async share(id: TerminalSessionId, agent: ShareAgentId): Promise<void> {
    this.note(`share ${id} with ${agent}`)
  }

  async stop(id: TerminalSessionId): Promise<void> {
    this.note(`stop ${id}`)
  }

  async offeredTabs(): Promise<AttachQuestion> {
    if (this.error) throw this.error
    const { looking, question } = this
    await looking
    return question
  }

  private note(call: string): void {
    if (this.error) throw this.error
    this.calls.push(call)
  }
}
