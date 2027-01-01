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
  /** What the next message is sent with: the effort only where the model has it. */
  engine: Ref<ChatEngine>
  isLoading: Ref<boolean>
  /** Why the models are not known, or null. */
  failure: Ref<CallFailure | null>
  /** Null while the model of the engine is not among `models`. */
  modelOf(engine: ChatEngine): ChatModel | null
  /** The engine as its model can have it: the effort only where the model has it. */
  offered(engine: ChatEngine): ChatEngine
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

  const modelOf = ({ model }: ChatEngine) =>
    models.value.find(({ value }) => value === model) ?? null
  function offered(engine: ChatEngine): ChatEngine {
    const isOffered = !models.value.length || modelOf(engine)?.efforts.includes(engine.effort)
    return { model: engine.model, effort: isOffered ? engine.effort : '' }
  }
  const engine = computed(() => offered(chosen.value))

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
    engine,
    isLoading,
    failure,
    modelOf,
    offered,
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
