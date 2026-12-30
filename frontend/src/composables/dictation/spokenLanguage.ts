/** What stands in for a language that no model was taught. */
const usualLanguage = 'en'

/**
 * Returns the language to write down: the chosen one, unless it is not offered, as the
 * language of the system may be.
 *
 * @example spokenLanguage('pt', ['en', 'pt']) // 'pt'
 */
export function spokenLanguage(chosen: string, offered: readonly string[]): string {
  return offered.includes(chosen) ? chosen : usualLanguage
}
