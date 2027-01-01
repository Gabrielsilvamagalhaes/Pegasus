import { defineStore } from 'pinia'
import { type Ref, ref } from 'vue'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'

/** Whether the chat and its agents come back when Pegasus starts. */
export interface ChatReopeningStore {
  /** Null until the backend answered. */
  isOn: Ref<boolean | null>
  load(service: ChatAgentsService): Promise<void>
  /** Rejects when the choice was not saved, which then stays as it was. */
  choose(service: ChatAgentsService, isOn: boolean): Promise<void>
}

/**
 * The choice about the chat of the last time, for the settings and for who asks before
 * Pegasus closes.
 *
 * @example await useChatReopeningStore().choose(service, false)
 */
export const useChatReopeningStore = defineStore('chatReopening', (): ChatReopeningStore => {
  const isOn = ref<boolean | null>(null)
  return {
    isOn,
    load: async (service) => {
      try {
        isOn.value = await service.reopensChat()
      } catch (error) {
        console.info(JSON.stringify({ event: 'chat_reopening_unread', reason: String(error) }))
      }
    },
    choose: async (service, wanted) => {
      await service.setReopensChat(wanted)
      isOn.value = wanted
    },
  }
})
