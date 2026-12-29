import type {
  KeyCombination,
  ShortcutAction,
  ShortcutBindings,
  ShortcutSlot,
} from '../../types/shortcuts/shortcut'
import { shortcutActions } from './defaultShortcuts'

/**
 * What giving a combination to an action means.
 *
 * - `free`, `unchanged`: it can have it.
 * - `taken`: it can, and `owner` loses it.
 * - `forShell`: it can, and programs in the terminal lose it.
 * - `repeated`, `stopsCommand`, `ofTerminal`, `forTyping`: it cannot.
 */
export type ShortcutVerdict =
  | {
      kind:
        | 'free'
        | 'unchanged'
        | 'forShell'
        | 'repeated'
        | 'stopsCommand'
        | 'ofTerminal'
        | 'forTyping'
    }
  | { kind: 'taken'; owner: ShortcutAction; isOnlyOne: boolean }

/** Whether the keys can be saved, though something may lose them. */
export type VerdictWeight = 'good' | 'warning' | 'refused'

const weights: Record<ShortcutVerdict['kind'], VerdictWeight> = {
  free: 'good',
  unchanged: 'good',
  taken: 'warning',
  forShell: 'warning',
  repeated: 'refused',
  stopsCommand: 'refused',
  ofTerminal: 'refused',
  forTyping: 'refused',
}

/**
 * How a verdict is shown and whether it can be saved.
 *
 * @example weightOf({ kind: 'free' }) // 'good'
 */
export function weightOf({ kind }: ShortcutVerdict): VerdictWeight {
  return weights[kind]
}

/** Shift+Insert and the like type nothing, and neither do the function keys. */
const typesNothing = /^(Shift\+)?(F\d+|Insert)$/

function refusalOf(
  action: ShortcutAction,
  combination: KeyCombination,
): 'stopsCommand' | 'ofTerminal' | 'forTyping' | null {
  if (combination === 'Ctrl+C') return 'stopsCommand'
  if (combination === 'Ctrl+V') return 'ofTerminal'
  const isHeld = /^(Ctrl|Alt)\+/.test(combination)
  // A suggestion is taken with the keys of the line, and only while there is one.
  if (isHeld || action === 'takeSuggestion' || typesNothing.test(combination)) return null
  return 'forTyping'
}

/**
 * Judges a combination for one slot of an action.
 *
 * @example verdictOf(bindings, { action: 'chat', index: 0 }, 'Ctrl+Shift+Y') // { kind: 'free' }
 */
export function verdictOf(
  bindings: ShortcutBindings,
  { action, index }: ShortcutSlot,
  combination: KeyCombination,
): ShortcutVerdict {
  const refusal = refusalOf(action, combination)
  if (refusal) return { kind: refusal }
  const place = bindings[action].indexOf(combination)
  if (place >= 0) return { kind: place === index ? 'unchanged' : 'repeated' }
  const owner = shortcutActions.find((other) => bindings[other].includes(combination))
  if (owner) return { kind: 'taken', owner, isOnlyOne: bindings[owner].length === 1 }
  // An editor of files is no program of the terminal.
  if (/^Ctrl\+[A-Z]$/.test(combination) && action !== 'saveFile') return { kind: 'forShell' }
  return { kind: 'free' }
}
