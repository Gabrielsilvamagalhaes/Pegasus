import { defineStore } from 'pinia'
import { computed, type Ref, ref, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ChatEngineStorage } from '../../services/chat/chatEngineStorage'
import type { ChatService } from '../../services/chat/chatService'
import type { ChatEngine, ChatModel } from '../../types/chat/chatEngine'

/** What answers in the chat, and what else could. */
export interface ChatEngineStore {
  /** Empty until Claude Code was asked. The default is the first one. */
  models: Ref<readonly ChatModel[]>
  /** Null while the chosen model is not among `models`. */
  model: Ref<ChatModel | null>
  /** What the next message is sent with: the effort only where the model has it. */
  engine: Ref<ChatEngine>
  isLoading: Ref<boolean>
  /** Why the models are not known, or null. */
  failure: Ref<CallFailure | null>
  /** Takes the choice of the last run, and keeps the later ones there. */
  keepIn(storage: ChatEngineStorage | null): void
  /** Asks for the models, unless they are known. */
  load(service: ChatService): Promise<void>
  choose(change: Partial<ChatEngine>): void
}

/**
 * The model and the effort of the chat. One choice counts for every chat, from the next
 * message on.
 *
 * @example const engines = useChatEngineStore(); engines.choose({ model: 'sonnet' })
 */
export const useChatEngineStore = defineStore('chatEngine', (): ChatEngineStore => {
  const models = shallowRef<readonly ChatModel[]>([])
  const chosen = shallowRef<ChatEngine>({ model: '', effort: '' })
  const isLoading = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  let kept: ChatEngineStorage | null = null

  const model = computed(
    () => models.value.find(({ value }) => value === chosen.value.model) ?? null,
  )
  const engine = computed(() => {
    const { model: value, effort } = chosen.value
    const isOffered = !models.value.length || model.value?.efforts.includes(effort)
    return { model: value, effort: isOffered ? effort : '' }
  })

  async function load(service: ChatService): Promise<void> {
    if (isLoading.value || models.value.length) return
    isLoading.value = true
    failure.value = null
    try {
      models.value = await service.models()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
    isLoading.value = false
  }

  return {
    models,
    model,
    engine,
    isLoading,
    failure,
    keepIn: (storage) => {
      if (kept || !storage) return
      kept = storage
      chosen.value = storage.load()
    },
    load,
    choose: (change) => {
      chosen.value = { ...chosen.value, ...change }
      kept?.save(chosen.value)
    },
  }
})
