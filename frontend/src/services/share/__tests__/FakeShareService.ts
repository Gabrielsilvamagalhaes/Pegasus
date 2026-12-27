import type { ShareAgent, ShareAgentId, TabChoice } from '../../../types/share/share'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { ShareService } from '../shareService'

/** An agent that connected at noon, overridable field by field. */
export function shareAgent(id: ShareAgentId, over: Partial<ShareAgent> = {}): ShareAgent {
  return { id, connectedAt: Date.UTC(2026, 11, 27, 12), sessions: 0, ...over }
}

/**
 * Records what the user does as "share <tab> with <agent>", "stop <tab>" and
 * "choose <tab>". Set `error` to make every call reject with it, and `choosing` to
 * hold choices back until it resolves.
 */
export class FakeShareService implements ShareService {
  error: Error | null = null
  choosing: Promise<void> = Promise.resolve()
  readonly calls: string[] = []

  constructor(
    public agents: ShareAgent[] = [shareAgent('agent-a')],
    public choice: TabChoice = { tabs: [], chosen: '' },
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

  async offeredTabs(): Promise<TabChoice> {
    if (this.error) throw this.error
    return this.choice
  }

  async chooseTab(_: TerminalSessionId, chosen: TerminalSessionId): Promise<void> {
    await this.choosing
    this.note(`choose ${chosen}`)
  }

  private note(call: string): void {
    if (this.error) throw this.error
    this.calls.push(call)
  }
}
