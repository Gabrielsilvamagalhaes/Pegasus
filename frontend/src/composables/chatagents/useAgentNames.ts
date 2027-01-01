import { useI18n } from 'vue-i18n'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'

/**
 * Names agents in a sentence, such as "Agent 1 and Agent 3".
 *
 * @example const namesOf = useAgentNames(); namesOf([1, 3])
 */
export function useAgentNames(): (numbers: readonly ChatAgentNumber[]) => string {
  const { t, locale } = useI18n()
  return (numbers) =>
    new Intl.ListFormat(locale.value).format(
      numbers.map((number) => t('chatagents.name', { number })),
    )
}
