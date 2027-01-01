import type { TabId } from '../../types/tabs/tab'

/**
 * The field of a tab's terminal, which takes what the user types. Null while it has none, as a
 * tab without a connection.
 *
 * @example terminalFieldOf(tabId)?.focus()
 */
export function terminalFieldOf(tabId: TabId): HTMLElement | null {
  return document.querySelector(`[data-panel="${tabId}"] .screen textarea`)
}
