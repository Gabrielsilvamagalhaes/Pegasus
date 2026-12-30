import type { ChatSnapshot } from '../../../types/chat/chat'
import type {
  ChatAgent,
  ChatAgentNumber,
  ChatAgentsStatus,
} from '../../../types/chatagents/chatAgent'
import { chatSnapshot, type FakeChatService } from '../../chat/__tests__/FakeChatService'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ChatAgentsService } from '../chatAgentsService'

/** An agent with nothing to do, overridable field by field. */
export function chatAgent(number: ChatAgentNumber, over: Partial<ChatAgent> = {}): ChatAgent {
  return { number, title: '', state: 'ready', waitsFor: [], sessions: [], ...over }
}

/**
 * Keeps the agents in memory beside the chats of a FakeChatService, which shows the one in
 * front. Set `error` to make the next calls that can fail reject with it.
 */
export class FakeChatAgentsService implements ChatAgentsService {
  error: Error | null = null
  readonly calls: string[] = []
  readonly listeners = new Set<() => void>()
  private readonly kept = new Map<ChatAgentNumber, ChatSnapshot>()
  private current: ChatAgentsStatus

  constructor(
    private readonly chats: FakeChatService,
    agents: ChatAgent[] = [chatAgent(1)],
    isSeveral = true,
  ) {
    this.current = { isSeveral, isPaused: false, front: 1, max: 4, agents }
  }

  async status(): Promise<ChatAgentsStatus> {
    return this.current
  }

  onChanged(listener: () => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  async setSeveral(isSeveral: boolean): Promise<void> {
    this.note(`setSeveral ${isSeveral}`)
    const front = this.current.agents.filter(({ number }) => number === this.current.front)
    this.change({ isSeveral, agents: front })
  }

  async open(): Promise<ChatSnapshot> {
    this.note('open')
    const number = this.current.agents.length + 1
    this.change({ agents: [...this.current.agents, chatAgent(number)] })
    return this.bringToFront(number)
  }

  async select(number: ChatAgentNumber): Promise<ChatSnapshot> {
    this.note(`select ${number}`)
    return this.bringToFront(number)
  }

  async close(number: ChatAgentNumber): Promise<ChatSnapshot> {
    this.note(`close ${number}`)
    const agents = this.current.agents.filter((agent) => agent.number !== number)
    this.change({ agents })
    return this.bringToFront(agents[0]?.number ?? 1)
  }

  async letGoOn(): Promise<void> {
    this.note('letGoOn')
    this.change({ isPaused: false })
  }

  /** Changes the agents and tells the listeners. */
  change(over: Partial<ChatAgentsStatus>): void {
    this.current = { ...this.current, ...over }
    for (const listener of this.listeners) listener()
  }

  private note(call: string): void {
    if (this.error) throw this.error
    this.calls.push(call)
  }

  private bringToFront(number: ChatAgentNumber): ChatSnapshot {
    const { chat } = this.chats
    this.kept.set(chat.agent, chat)
    const next = this.kept.get(number) ?? chatSnapshot({ agent: number, id: `chat-${number}` })
    this.chats.chat = next
    this.change({ front: number })
    return next
  }
}
