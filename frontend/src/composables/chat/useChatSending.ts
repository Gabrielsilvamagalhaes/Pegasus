import { nextTick, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatAttachmentStore } from '../../stores/chat/useChatAttachmentStore'
import { useChatStore } from '../../stores/chat/useChatStore'
import type { ChatAttachment } from '../../types/chat/attachment'
import type { ChatEngine } from '../../types/chat/chatEngine'
import type { ChatPlace } from './useChatPlace'
import type { Conversation } from './useConversation'

/** The two ways a message leaves the chat. */
export interface ChatSending {
  /** Sends what the user typed and attached, and empties both once it is on its way. */
  sendDraft(): Promise<void>
  /** Sends the last question once more. */
  retry(): Promise<void>
}

/**
 * Sends messages to the agent in front, with the tab and the engine that are chosen.
 * `onSent` is called when the message shows.
 *
 * @example const { sendDraft, retry } = useChatSending(conversation, place, engine, goToEnd)
 */
export function useChatSending(
  { chat, send }: Pick<Conversation, 'chat' | 'send'>,
  place: Pick<ChatPlace, 'address'>,
  engine: Readonly<Ref<ChatEngine>>,
  onSent: () => void,
): ChatSending {
  const { t } = useI18n()
  const store = useChatStore()
  const attached = useChatAttachmentStore()

  let isLeaving = false

  async function sendAll(text: string, files: readonly ChatAttachment[] = []): Promise<boolean> {
    const attachments = files.map(({ id }) => id)
    const isSent = await send({ text, attachments, ...place.address(), ...engine.value })
    await nextTick()
    if (isSent) onSent()
    return isSent
  }
  async function sendDraft(): Promise<void> {
    const text = store.draft
    const agent = chat.value?.agent ?? 1
    const { files } = attached.trayOf(agent)
    if (!(await sendAll(text, files))) return
    store.clearDraft(agent, text)
    const sent = files.map(({ id }) => id)
    attached.takeOff(agent, sent)
    attached.forgetRefusals(agent)
  }
  return {
    sendDraft: async () => {
      // An agent that works takes messages too, so a second Enter would send the same again.
      if (isLeaving) return
      isLeaving = true
      await sendDraft()
      isLeaving = false
    },
    retry: async () => {
      const asked = chat.value?.items.findLast(
        ({ kind }) => kind === 'user' || kind === 'from_agent',
      )
      // What another agent asked must not come again as if the user had.
      if (asked?.kind === 'user') await sendAll(asked.text, asked.attachments)
      else if (asked) await sendAll(t('chatagents.retry'))
    },
  }
}
