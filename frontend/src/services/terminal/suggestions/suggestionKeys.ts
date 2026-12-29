import type { PressedKeys } from '../../shortcuts/keyCombination'
import type { ReadShortcut } from '../terminalShortcuts'
import type { DrawnSuggestion } from './drawSuggestion'

/** The part of a KeyboardEvent that tells what a key does to a suggestion. */
export type SuggestionKeys = PressedKeys & Pick<KeyboardEvent, 'type'>

/** Shift with a Tab that takes suggestions, unless the user gave that another meaning. */
function isShellCompletion(
  { key, ctrlKey, altKey, shiftKey, metaKey }: SuggestionKeys,
  actionOf: ReadShortcut,
): boolean {
  if (key !== 'Tab' || !shiftKey) return false
  const pressed = { key, ctrlKey, altKey, metaKey }
  return (
    actionOf({ ...pressed, shiftKey: true }) === null &&
    actionOf({ ...pressed, shiftKey: false }) === 'takeSuggestion'
  )
}

/**
 * Uses a key on the suggestion, and tells whether it did. The user chooses the keys that
 * take it. Tab, one of them at first, is also how a shell completes a line: without a
 * suggestion it goes there, and with one Shift+Tab does.
 *
 * @example if (usesSuggestionKey(event, suggestion, actionOf)) event.preventDefault()
 */
export function usesSuggestionKey(
  keys: SuggestionKeys,
  suggestion: Pick<DrawnSuggestion, 'accept' | 'completeInShell'>,
  actionOf: ReadShortcut,
): boolean {
  if (keys.type !== 'keydown') return false
  if (actionOf(keys) === 'takeSuggestion') return suggestion.accept()
  return isShellCompletion(keys, actionOf) && suggestion.completeInShell()
}
