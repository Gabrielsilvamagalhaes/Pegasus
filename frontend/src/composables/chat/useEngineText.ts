import { useI18n } from 'vue-i18n'
import { useChatEngineStore } from '../../stores/chat/useChatEngineStore'
import type { ChatEngine } from '../../types/chat/chatEngine'

/**
 * Names a model and its effort in a few words, or nothing while the model is not known.
 *
 * @example const engineText = useEngineText(); engineText({ model: 'haiku', effort: 'low' })
 */
export function useEngineText(): (engine: ChatEngine) => string {
  const { t, te } = useI18n()
  const engines = useChatEngineStore()

  /** A later Claude Code can have levels that this version has no words for. */
  function effortName(effort: string): string {
    const key = `chat.engine.efforts.${effort}.name`
    return effort && te(key) ? t(key) : effort
  }
  return (engine) => {
    const modelName = engines.modelOf(engine)?.name || engine.model
    return [modelName, effortName(engine.effort)].filter(Boolean).join(' · ')
  }
}
