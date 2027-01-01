import { type ComputedRef, computed, type Ref } from 'vue'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import { useChatEngineStore } from '../../stores/chat/useChatEngineStore'
import type { ChatEngine } from '../../types/chat/chatEngine'
import type { ChatAgentsStatus } from '../../types/chatagents/chatAgent'

/** What answers in the open chat, and how the user changes it. */
export interface FrontEngine {
  engine: ComputedRef<ChatEngine>
  choose(change: Partial<ChatEngine>): Promise<void>
}

/**
 * The engine of the agent in front. One that another agent opened with a model of its own
 * keeps that apart: what the user chooses there counts for it alone.
 *
 * @example const { engine, choose } = useFrontEngine(service, status)
 */
export function useFrontEngine(
  service: ChatAgentsService | null,
  status: Readonly<Ref<ChatAgentsStatus | null>>,
): FrontEngine {
  const engines = useChatEngineStore()
  const front = computed(() =>
    status.value?.agents.find(({ number }) => number === status.value?.front),
  )
  const own = computed(() => front.value?.ownEngine ?? null)

  async function choose(change: Partial<ChatEngine>): Promise<void> {
    if (!service || !front.value || !own.value) return engines.choose(change)
    const engine = engines.offered({ ...own.value, ...change })
    await service.chooseEngine(front.value.number, engine).catch((error: unknown) => {
      // The button goes on showing the engine the agent has.
      console.info(JSON.stringify({ event: 'chat_agent_engine_kept', reason: String(error) }))
    })
  }
  return {
    engine: computed(() => (own.value ? engines.offered(own.value) : engines.engine)),
    choose,
  }
}
