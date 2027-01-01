import type { ChatAttachment } from '../../../types/chat/attachment'
import type {
  ChatChange,
  ChatId,
  ChatItem,
  ChatMessage,
  ChatSnapshot,
  ChatSummary,
  ChatWaitingId,
  ChatWaitingMessage,
  ClaudeSignIn,
} from '../../../types/chat/chat'
import type { ChatModel } from '../../../types/chat/chatEngine'
import type { ChatSkill } from '../../../types/chat/chatSkill'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ChatService } from '../chatService'

/** A line of a chat, by default something the agent said. */
export function chatItem(over: Partial<ChatItem> = {}): ChatItem {
  return {
    position: 0,
    kind: 'agent',
    state: 'done',
    text: '',
    attachments: [],
    tool: '',
    engine: { model: '', effort: '' },
    sessionId: '',
    exitCode: null,
    connectionId: '',
    database: '',
    rowCount: null,
    ...over,
  }
}

/** A file of a sent message, overridable field by field. */
export function chatAttachment(over: Partial<ChatAttachment> = {}): ChatAttachment {
  return { id: 'file-1', name: 'app.log', kind: 'text', size: 1024, ...over }
}

/** A message that waits for the agent, overridable field by field. */
export function chatWaiting(over: Partial<ChatWaitingMessage> = {}): ChatWaitingMessage {
  return {
    id: 'waiting-1',
    text: '',
    attachments: [],
    skill: '',
    isUrgent: false,
    isReturned: false,
    ...over,
  }
}

/** A skill of the user, overridable field by field. */
export function chatSkill(name: string, over: Partial<ChatSkill> = {}): ChatSkill {
  return { name, plugin: '', description: '', argumentHint: '', ...over }
}

/** An empty chat, overridable field by field. */
export function chatSnapshot(over: Partial<ChatSnapshot> = {}): ChatSnapshot {
  return {
    agent: 1,
    revision: 1,
    id: 'chat-1',
    title: '',
    turn: 'idle',
    failure: null,
    context: null,
    waiting: [],
    items: [],
    ...over,
  }
}

/** The default, two models with levels of effort and one without. */
export function chatModels(): ChatModel[] {
  const efforts = ['low', 'medium', 'high', 'xhigh', 'max']
  return [
    { value: '', name: 'Opus 5.6', note: '', efforts },
    { value: 'opus', name: 'Opus 5.6', note: 'For complex work', efforts },
    { value: 'sonnet', name: 'Sonnet 5.6', note: 'For simpler tasks', efforts },
    { value: 'haiku', name: 'Haiku 4.5', note: 'For quick answers', efforts: [] },
  ]
}

/**
 * Keeps one chat in memory and lets a test play the agent with `change`. Set `error` to
 * make the next calls that can fail reject with it.
 */
export class FakeChatService implements ChatService {
  error: Error | null = null
  signedIn: ClaudeSignIn = 'signed_in'
  summaries: ChatSummary[] = []
  taught: ChatSkill[] = []
  readonly sent: ChatMessage[] = []
  readonly calls: string[] = []
  readonly listeners = new Set<(change: ChatChange) => void>()

  constructor(public chat: ChatSnapshot = chatSnapshot()) {}

  async current(): Promise<ChatSnapshot> {
    return this.chat
  }

  onChanged(listener: (change: ChatChange) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  async signIn(): Promise<ClaudeSignIn> {
    this.calls.push('signIn')
    return this.signedIn
  }

  async models(): Promise<ChatModel[]> {
    this.calls.push('models')
    if (this.error) throw this.error
    return chatModels()
  }

  async skills(): Promise<ChatSkill[]> {
    this.calls.push('skills')
    if (this.error) throw this.error
    return this.taught
  }

  async send(message: ChatMessage): Promise<void> {
    if (this.error) throw this.error
    this.sent.push(message)
    if (this.chat.turn !== 'idle') return this.keepWaiting(message)
    const position = this.chat.items.length
    this.change({ turn: 'working', failure: null }, [
      chatItem({
        position,
        kind: 'user',
        text: message.text,
        attachments: message.attachments.map((id) => chatAttachment({ id })),
      }),
    ])
  }

  async takeBack(id: ChatWaitingId): Promise<void> {
    if (this.error) throw this.error
    this.calls.push(`takeBack ${id}`)
    this.change({ waiting: this.chat.waiting.filter((message) => message.id !== id) })
  }

  async sendNow(id: ChatWaitingId): Promise<void> {
    if (this.error) throw this.error
    this.calls.push(`sendNow ${id}`)
    const waiting = this.chat.waiting.map((message) =>
      message.id === id ? { ...message, isUrgent: true } : message,
    )
    this.change({ waiting })
  }

  async stop(): Promise<void> {
    this.calls.push('stop')
  }

  async startNew(): Promise<ChatSnapshot> {
    this.calls.push('startNew')
    return this.replace(chatSnapshot({ id: `${this.chat.id}+` }))
  }

  async earlier(): Promise<ChatSummary[]> {
    if (this.error) throw this.error
    return this.summaries
  }

  async open(id: ChatId): Promise<ChatSnapshot> {
    if (this.error) throw this.error
    this.calls.push(`open ${id}`)
    return this.replace(chatSnapshot({ id, title: id }))
  }

  async openInstead(id: ChatId): Promise<ChatSnapshot> {
    this.calls.push(`openInstead ${id}`)
    return this.replace(chatSnapshot({ id, title: id }))
  }

  async remove(id: ChatId): Promise<ChatSnapshot> {
    if (this.error) throw this.error
    this.calls.push(`remove ${id}`)
    this.summaries = this.summaries.filter((summary) => summary.id !== id)
    return this.chat
  }

  /** Changes the open chat and tells the listeners. `items` replace or add lines. */
  change(over: Partial<ChatChange>, items: ChatItem[] = []): void {
    const { growth = null, ...rest } = over
    const all = [...this.chat.items]
    for (const item of items) all[item.position] = item
    const grown = growth && all[growth.position]
    if (grown) all[growth.position] = { ...grown, text: grown.text + growth.text }
    this.chat = { ...this.chat, ...rest, revision: this.chat.revision + 1, items: all }
    for (const listener of this.listeners) listener({ ...this.chat, items, growth })
  }

  private keepWaiting({ text, attachments }: ChatMessage): void {
    const files = attachments.map((id) => chatAttachment({ id }))
    const message = chatWaiting({ id: `waiting-${this.sent.length}`, text, attachments: files })
    this.change({ waiting: [...this.chat.waiting, message] })
  }

  private replace(chat: ChatSnapshot): ChatSnapshot {
    this.chat = { ...chat, revision: this.chat.revision + 1 }
    return this.chat
  }
}
