import { type Ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ChatService } from '../../services/chat/chatService'
import type { ChatId, ChatSummary } from '../../types/chat/chat'

export interface EarlierChats {
  /** Null until the backend answered. */
  chats: Readonly<ShallowRef<readonly ChatSummary[] | null>>
  failure: Readonly<Ref<CallFailure | null>>
  /** Takes a deleted chat off the list. */
  drop(id: ChatId): void
}

/**
 * Reads the earlier chats once, the latest first.
 *
 * @example const { chats, drop } = useEarlierChats(service)
 */
export function useEarlierChats(service: ChatService): EarlierChats {
  const chats = shallowRef<readonly ChatSummary[] | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  service
    .earlier()
    .then((earlier) => {
      chats.value = earlier
    })
    .catch((error: unknown) => {
      failure.value = readCallFailure(error)
    })
  return {
    chats,
    failure,
    drop: (id) => {
      chats.value = chats.value?.filter((chat) => chat.id !== id) ?? null
    },
  }
}
