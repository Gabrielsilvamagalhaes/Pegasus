import type { DrawnSuggestion } from './drawSuggestion'

/** The part of a KeyboardEvent that tells what a key does to a suggestion. */
export type SuggestionKeys = Pick<
  KeyboardEvent,
  'type' | 'key' | 'ctrlKey' | 'shiftKey' | 'altKey' | 'metaKey'
>

/**
 * Uses a key on the suggestion, and tells whether it did. Tab takes it, as does the right
 * arrow, which does nothing at the end of a line, where suggestions are. Tab is also how a
 * shell completes a line: without a suggestion it goes there, and with one Shift+Tab does.
 *
 * @example if (usesSuggestionKey(event, suggestion)) event.preventDefault()
 */
export function usesSuggestionKey(
  keys: SuggestionKeys,
  suggestion: Pick<DrawnSuggestion, 'accept' | 'completeInShell'>,
): boolean {
  if (keys.type !== 'keydown' || keys.ctrlKey || keys.altKey || keys.metaKey) return false
  if (keys.key === 'Tab') return keys.shiftKey ? suggestion.completeInShell() : suggestion.accept()
  return keys.key === 'ArrowRight' && !keys.shiftKey && suggestion.accept()
}
