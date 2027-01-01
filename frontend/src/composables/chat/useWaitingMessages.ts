import { type ComputedRef, computed, type Ref, watch } from 'vue'
import type { ChatService } from '../../services/chat/chatService'
import { useChatAttachmentStore } from '../../stores/chat/useChatAttachmentStore'
import { useChatStore } from '../../stores/chat/useChatStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { ChatSnapshot, ChatWaitingId, ChatWaitingMessage } from '../../types/chat/chat'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import type { Conversation } from './useConversation'

/** What the user sent while the agent works, and what they can still do with it. */
export interface WaitingMessages {
  /** Those the agent is going to read, the oldest first. */
  waiting: ComputedRef<readonly ChatWaitingMessage[]>
  /** Takes the message back to the field, before what is typed there. */
  edit(message: ChatWaitingMessage): Promise<void>
  remove(message: ChatWaitingMessage): Promise<void>
  sendNow(message: ChatWaitingMessage): Promise<void>
}

/**
 * Takes what an ended answer did not read off the backend, each once, and hands it on in the
 * order the user wrote it.
 */
function useReturnedMessages(
  service: Pick<ChatService, 'takeBack'>,
  chat: Readonly<Ref<ChatSnapshot | null>>,
  putBack: (agent: ChatAgentNumber, messages: readonly ChatWaitingMessage[]) => void,
): void {
  const taken = new Set<ChatWaitingId>()
  const isTaken = ({ id }: ChatWaitingMessage) =>
    service.takeBack(id).then(
      () => true,
      () => {
        taken.delete(id)
        return false
      },
    )
  async function takeReturned({ agent, turn, waiting }: ChatSnapshot): Promise<void> {
    // They come back one by one. Before the end the order is not known.
    if (turn === 'stopping') return
    const returned = waiting.filter(({ id, isReturned }) => isReturned && !taken.has(id))
    if (!returned.length) return
    for (const { id } of returned) taken.add(id)
    const areTaken = await Promise.all(returned.map(isTaken))
    putBack(
      agent,
      returned.filter((_, index) => areTaken[index]),
    )
  }
  watch(chat, (now) => now && void takeReturned(now), { immediate: true })
}

/**
 * Follows the messages that wait for the agent in front. Those that an answer left unread
 * go back to the field by themselves.
 *
 * @example const { waiting, edit, sendNow } = useWaitingMessages(service, conversation)
 */
export function useWaitingMessages(
  service: Pick<ChatService, 'takeBack'>,
  conversation: Pick<Conversation, 'chat' | 'takeBack' | 'sendNow'>,
): WaitingMessages {
  const { chat } = conversation
  const store = useChatStore()
  const attached = useChatAttachmentStore()
  const panel = useChatPanelStore()

  function putBack(agent: ChatAgentNumber, messages: readonly ChatWaitingMessage[]): void {
    if (!messages.length) return
    store.putBackDraft(agent, messages.map(({ text }) => text).join('\n'))
    attached.putBack(
      agent,
      messages.flatMap(({ attachments }) => attachments),
    )
    panel.isFieldWanted = true
  }
  useReturnedMessages(service, chat, putBack)
  return {
    waiting: computed(() => chat.value?.waiting.filter(({ isReturned }) => !isReturned) ?? []),
    edit: async (message) => {
      const agent = chat.value?.agent ?? 1
      if (await conversation.takeBack(message.id)) putBack(agent, [message])
    },
    remove: async ({ id }) => {
      await conversation.takeBack(id)
      // The button that had the focus is gone.
      panel.isFieldWanted = true
    },
    sendNow: async ({ id }) => {
      await conversation.sendNow(id)
      panel.isFieldWanted = true
    },
  }
}
