import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ChatService } from '../../services/chat/chatService'
import type { ChatId, ChatMessage, ChatSnapshot } from '../../types/chat/chat'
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
  stop(): Promise<void>
  startNew(): Promise<void>
  open(id: ChatId): Promise<boolean>
  /** Says whether the chat is deleted. */
  remove(id: ChatId): Promise<boolean>
}

/** Follows the chat of the backend, whatever order its answers and changes come in. */
function useFollowedChat(service: ChatService) {
  const chat = shallowRef<ChatSnapshot | null>(null)
  const queue = createChatChangeQueue()
  let isLoading = false

  function settle(): void {
    if (!chat.value) return
    const next = queue.applyTo(chat.value)
    chat.value = next.chat
    if (next.isMissing) void load()
  }
  function show(snapshot: ChatSnapshot): void {
    if (!chat.value || snapshot.revision >= chat.value.revision) chat.value = snapshot
    settle()
  }
  async function load(): Promise<void> {
    if (isLoading) return
    isLoading = true
    const loaded = await service.current().catch((error: unknown) => {
      console.info(JSON.stringify({ event: 'chat_unread', reason: String(error) }))
      return null
    })
    isLoading = false
    if (loaded) show(loaded)
  }

  onScopeDispose(
    service.onChanged((change) => {
      queue.add(change)
      settle()
    }),
  )
  void load()
  return { chat, show }
}

/**
 * Holds the open chat while the scope lives. One thing the user asks for goes on at a
 * time, apart from stopping an answer.
 *
 * @example const { chat, send, stop } = useConversation(service)
 */
export function useConversation(service: ChatService): Conversation {
  const { chat, show } = useFollowedChat(service)
  const failure = shallowRef<CallFailure | null>(null)
  const isBusy = ref(false)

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

  return {
    chat,
    failure,
    isBusy,
    send: (message) => exclusively(() => service.send(message)),
    stop: async () => void (await attempt(() => service.stop())),
    startNew: async () => void (await exclusively(async () => show(await service.startNew()))),
    open: (id) => exclusively(async () => show(await service.open(id))),
    remove: (id) => exclusively(async () => show(await service.remove(id))),
  }
}
