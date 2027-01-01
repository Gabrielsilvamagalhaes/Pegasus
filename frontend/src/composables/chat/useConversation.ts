import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ChatService } from '../../services/chat/chatService'
import type { ChatId, ChatMessage, ChatSnapshot, ChatWaitingId } from '../../types/chat/chat'
import { createChatChangeQueue } from './chatChanges'

/** The open chat and what the user can do with it. */
export interface Conversation {
  /** Null until the backend answered. */
  chat: Readonly<ShallowRef<ChatSnapshot | null>>
  /** Why the last thing the user asked for was not done, or null. */
  failure: Readonly<ShallowRef<CallFailure | null>>
  /** Whether something the user asked for is on its way. */
  isBusy: Readonly<Ref<boolean>>
  /** Says whether the message was sent. */
  send(message: ChatMessage): Promise<boolean>
  /** Says whether a message that waited is back. */
  takeBack(id: ChatWaitingId): Promise<boolean>
  /** Interrupts the agent for a message that waits. */
  sendNow(id: ChatWaitingId): Promise<void>
  stop(): Promise<void>
  startNew(): Promise<void>
  /**
   * Goes on with an earlier chat. It fails with `chat.agents_working` when that would end
   * the work of an agent.
   */
  open(id: ChatId): Promise<boolean>
  /** Opens it and ends that work. */
  openInstead(id: ChatId): Promise<boolean>
  /** Takes back a failure that is shown in another way. */
  forgetFailure(): void
  /** Says whether the chat is deleted. */
  remove(id: ChatId): Promise<boolean>
  /**
   * Shows the chat that a call brings to the front, such as the one of another agent. The
   * last call counts, whichever answers first.
   */
  goTo(call: () => Promise<ChatSnapshot>): Promise<boolean>
}

/** Follows the chat of the backend, whatever order its answers and changes come in. */
function useFollowedChat(service: ChatService) {
  const chat = shallowRef<ChatSnapshot | null>(null)
  const queue = createChatChangeQueue()
  let isLoading = false
  /** Counts what the user went to, which makes a chat asked for before that an old one. */
  let visits = 0

  function settle(): void {
    if (!chat.value) return
    const next = queue.applyTo(chat.value)
    chat.value = next.chat
    if (next.isMissing) void load()
  }
  function show(snapshot: ChatSnapshot): void {
    const { agent, revision } = chat.value ?? {}
    if (snapshot.agent !== agent || snapshot.revision >= (revision ?? 0)) chat.value = snapshot
    settle()
  }
  /** Shows a chat the user went to. */
  function visit(snapshot: ChatSnapshot): void {
    visits += 1
    const isOtherAgent = snapshot.agent !== chat.value?.agent
    show(snapshot)
    // What changed in it while it was on its way was not kept.
    if (isOtherAgent) void load()
  }
  async function load(): Promise<void> {
    if (isLoading) return
    isLoading = true
    const visit = visits
    const loaded = await service.current().catch((error: unknown) => {
      console.info(JSON.stringify({ event: 'chat_unread', reason: String(error) }))
      return null
    })
    isLoading = false
    if (visit !== visits) void load()
    else if (loaded) show(loaded)
  }

  onScopeDispose(
    service.onChanged((change) => {
      queue.add(change)
      settle()
    }),
  )
  void load()
  return { chat, visit }
}

/**
 * Holds the open chat while the scope lives. One thing the user asks for goes on at a
 * time, apart from stopping an answer and from what is done with the messages that wait.
 *
 * @example const { chat, send, stop } = useConversation(service)
 */
export function useConversation(service: ChatService): Conversation {
  const { chat, visit } = useFollowedChat(service)
  const failure = shallowRef<CallFailure | null>(null)
  const isBusy = ref(false)
  let lastCall = 0

  async function attempt(call: () => Promise<void>): Promise<boolean> {
    failure.value = null
    try {
      await call()
      return true
    } catch (error) {
      failure.value = readCallFailure(error)
      return false
    }
  }
  async function exclusively(call: () => Promise<void>): Promise<boolean> {
    if (isBusy.value) return false
    isBusy.value = true
    const isDone = await attempt(call)
    isBusy.value = false
    return isDone
  }
  function goTo(call: () => Promise<ChatSnapshot>): Promise<boolean> {
    lastCall += 1
    const own = lastCall
    return attempt(async () => {
      const snapshot = await call()
      if (own === lastCall) visit(snapshot)
    })
  }

  return {
    chat,
    failure,
    isBusy,
    send: (message) => exclusively(() => service.send(message)),
    takeBack: (id) => attempt(() => service.takeBack(id)),
    sendNow: async (id) => void (await attempt(() => service.sendNow(id))),
    stop: async () => void (await attempt(() => service.stop())),
    startNew: async () => void (await exclusively(async () => visit(await service.startNew()))),
    open: (id) => exclusively(async () => visit(await service.open(id))),
    openInstead: (id) => exclusively(async () => visit(await service.openInstead(id))),
    forgetFailure: () => {
      failure.value = null
    },
    remove: (id) => exclusively(async () => visit(await service.remove(id))),
    goTo,
  }
}
