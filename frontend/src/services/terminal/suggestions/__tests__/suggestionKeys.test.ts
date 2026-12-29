import { expect, test } from 'vitest'
import type { ShortcutAction } from '../../../../types/shortcuts/shortcut'
import { combinationOf, type PressedKeys } from '../../../shortcuts/keyCombination'
import { usesSuggestionKey } from '../suggestionKeys'

const plain = { ctrlKey: false, altKey: false, shiftKey: false, metaKey: false }

function press(key: string, held: Partial<PressedKeys>, bound: Record<string, ShortcutAction>) {
  const done: string[] = []
  const suggestion = {
    accept: () => done.push('accept') > 0,
    completeInShell: () => done.push('shell') > 0,
  }
  const actionOf = (pressed: PressedKeys) => bound[combinationOf(pressed) ?? ''] ?? null
  usesSuggestionKey({ type: 'keydown', ...plain, key, ...held }, suggestion, actionOf)
  return done.join()
}

const shift = { shiftKey: true }

test.each<[string, Partial<PressedKeys>, Record<string, ShortcutAction>, string]>([
  ['Tab', {}, { Tab: 'takeSuggestion' }, 'accept'],
  ['ArrowRight', {}, { Right: 'takeSuggestion' }, 'accept'],
  ['ArrowRight', shift, { Right: 'takeSuggestion' }, ''],
  ['Tab', shift, { Tab: 'takeSuggestion' }, 'shell'],
  ['Tab', {}, { Right: 'takeSuggestion' }, ''],
  ['Tab', shift, { Right: 'takeSuggestion' }, ''],
  ['Tab', shift, { Tab: 'takeSuggestion', 'Shift+Tab': 'copy' }, ''],
  [' ', { ctrlKey: true }, { 'Ctrl+Space': 'takeSuggestion' }, 'accept'],
])('%s with %o and the keys %o does "%s"', (key, held, bound, done) => {
  expect(press(key, held, bound)).toBe(done)
})
