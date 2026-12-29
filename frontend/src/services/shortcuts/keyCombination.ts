import type { KeyCombination } from '../../types/shortcuts/shortcut'

/** The part of a KeyboardEvent that a combination is made of. */
export type PressedKeys = Pick<KeyboardEvent, 'key' | 'ctrlKey' | 'shiftKey' | 'altKey' | 'metaKey'>

const modifierKeys = ['Control', 'Shift', 'Alt', 'AltGraph', 'Meta', 'CapsLock', 'Fn']
/** Keys that the webview cannot name. */
const unnamedKeys = ['Dead', 'Process', 'Unidentified', 'Compose']

/**
 * The modifiers that are held, in the order they are written.
 *
 * @example heldModifiers(keyboardEvent) // ['Ctrl', 'Shift']
 */
export function heldModifiers({
  ctrlKey,
  altKey,
  shiftKey,
}: Pick<PressedKeys, 'ctrlKey' | 'altKey' | 'shiftKey'>): string[] {
  return [ctrlKey && 'Ctrl', altKey && 'Alt', shiftKey && 'Shift'].filter((name) => name !== false)
}

function nameOfKey(key: string): string {
  if (key === ' ') return 'Space'
  if (key.length > 1) return key.replace(/^Arrow/, '')
  const upper = key.toUpperCase()
  return upper.length === 1 ? upper : key
}

/** Whether Shift chose the character already, as in `+`, so that naming it says it twice. */
function isShiftInKey(key: string): boolean {
  return key.length === 1 && key !== ' ' && key.toLowerCase() === key.toUpperCase()
}

/**
 * The keys of a press apart, the modifiers first, or null while only modifiers are held
 * and for a key of the desktop.
 *
 * @example keysOf(keyboardEvent) // ['Ctrl', 'Shift', 'P']
 */
export function keysOf(pressed: PressedKeys): string[] | null {
  // Named one by one: a KeyboardEvent has them in its prototype, which `...` leaves out.
  const { key, ctrlKey, altKey, shiftKey, metaKey } = pressed
  if (metaKey || modifierKeys.includes(key) || unnamedKeys.includes(key)) return null
  const held = heldModifiers({ ctrlKey, altKey, shiftKey: shiftKey && !isShiftInKey(key) })
  return [...held, nameOfKey(key)]
}

/**
 * Writes the keys of a press as they are kept and shown.
 *
 * @example combinationOf(keyboardEvent) // 'Ctrl+Shift+P'
 */
export function combinationOf(pressed: PressedKeys): KeyCombination | null {
  return keysOf(pressed)?.join('+') ?? null
}
