import type { ChatSnapshot } from '../../../types/chat/chat'
import type { ChatEngine } from '../../../types/chat/chatEngine'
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
  const nothing = { title: '', state: 'ready', waitsFor: [], sessions: [], client: '' } as const
  return { number, ...nothing, openedBy: 0, ownEngine: null, ...over }
}

/**
 * Keeps the agents in memory beside the chats of a FakeChatService, which shows the one in
 * front. Set `error` to make the next calls that can fail reject with it.
 */
export class FakeChatAgentsService implements ChatAgentsService {
  error: Error | null = null
  readonly calls: string[] = []
  reopens = true
  readonly listeners = new Set<() => void>()
  private readonly kept = new Map<ChatAgentNumber, ChatSnapshot>()
  private current: ChatAgentsStatus

  constructor(
    private readonly chats: FakeChatService,
    agents: ChatAgent[] = [chatAgent(1)],
    isSeveral = true,
  ) {
    const rest = {
      isPaused: false,
      isResting: false,
      canOpen: true,
      front: 1,
      max: 4,
      closed: [],
      cameBack: [],
    }
    this.current = { isSeveral, agents, ...rest }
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

  async setOpening(canOpen: boolean): Promise<void> {
    this.note(`setOpening ${canOpen}`)
    this.change({ canOpen })
  }

  async chooseEngine(number: ChatAgentNumber, ownEngine: ChatEngine): Promise<void> {
    this.note(`chooseEngine ${number} ${ownEngine.model} ${ownEngine.effort}`)
    const { agents } = this.current
    this.change({ agents: agents.map((a) => (a.number === number ? { ...a, ownEngine } : a)) })
  }

  async reopen(number: ChatAgentNumber): Promise<ChatSnapshot> {
    this.note(`reopen ${number}`)
    const { agents, closed } = this.current
    this.change({
      agents: [...agents, chatAgent(number)],
      closed: closed.filter((each) => each !== number),
    })
    return this.bringToFront(number)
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
    this.change({ agents, closed: [...this.current.closed, number] })
    return this.bringToFront(agents[0]?.number ?? 1)
  }

  async letGoOn(): Promise<void> {
    this.note('letGoOn')
    this.change({ isPaused: false, isResting: false })
  }

  async reopensChat(): Promise<boolean> {
    return this.reopens
  }

  async setReopensChat(isOn: boolean): Promise<void> {
    this.note(`setReopensChat ${isOn}`)
    this.reopens = isOn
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
