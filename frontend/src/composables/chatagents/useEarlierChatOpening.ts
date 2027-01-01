import { type Ref, shallowRef } from 'vue'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import { useChatStore } from '../../stores/chat/useChatStore'
import type { ChatId } from '../../types/chat/chat'
import type { Conversation } from '../chat/useConversation'

/** Going on with an earlier chat, which brings back the agents that worked in it. */
export interface EarlierChatOpening {
  /** The chat the user is asked about, as agents of now still work, or null. */
  asking: Readonly<Ref<ChatId | null>>
  /** Says whether the chat is open now. */
  open(id: ChatId): Promise<boolean>
  /** Opens the chat that was asked about, and ends the work. */
  confirm(): Promise<boolean>
  keep(): void
}

/**
 * Opens earlier chats, and asks first when that ends the work of an agent. An agent that
 * came back has no tab until the user chooses one.
 *
 * @example const { asking, open, confirm } = useEarlierChatOpening(service, conversation)
 */
export function useEarlierChatOpening(
  service: ChatAgentsService | null,
  conversation: Pick<Conversation, 'open' | 'openInstead' | 'failure' | 'forgetFailure'>,
): EarlierChatOpening {
  const chats = useChatStore()
  const asking = shallowRef<ChatId | null>(null)

  async function leaveTabs(): Promise<void> {
    const status = await service?.status().catch((error: unknown) => {
      console.info(JSON.stringify({ event: 'chat_agents_unread', reason: String(error) }))
    })
    for (const number of status?.cameBack ?? []) chats.choose(number, 'none')
  }
  async function open(id: ChatId): Promise<boolean> {
    if (await conversation.open(id)) {
      await leaveTabs()
      return true
    }
    if (conversation.failure.value?.code === 'chat.agents_working') {
      conversation.forgetFailure()
      asking.value = id
    }
    return false
  }
  async function confirm(): Promise<boolean> {
    const id = asking.value
    asking.value = null
    if (!id || !(await conversation.openInstead(id))) return false
    await leaveTabs()
    return true
  }
  return {
    asking,
    open,
    confirm,
    keep: () => {
      asking.value = null
    },
  }
}
