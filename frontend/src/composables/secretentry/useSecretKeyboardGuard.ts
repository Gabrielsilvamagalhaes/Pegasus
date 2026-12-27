import { onScopeDispose } from 'vue'
import { textFields } from '../../services/credentials/fieldInUse'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'

const keyboardEvents = ['keydown', 'keypress', 'keyup', 'beforeinput', 'paste'] as const
const controls = `button:not(:disabled), label, ${textFields}`

function swallow(event: Event): void {
  event.preventDefault()
  // Not immediate: whoever only watches the window still knows of the key.
  event.stopPropagation()
}

/** An input method writes in the focused field without any event to stop. */
function blurField(target: EventTarget | null): void {
  if (target instanceof HTMLElement && target.matches(textFields)) target.blur()
}

/**
 * Tells the keys that may not reach their target. Secret layers mark themselves
 * with `data-secret-layer`. While all of them wait under another layer, such as
 * the host editor, the keyboard belongs to that one.
 */
function useKeyOwnership(): (target: EventTarget | null) => boolean {
  const entries = useSecretEntryStore()
  return (target) => {
    if (!entries.held) return false
    const layers = [...document.querySelectorAll('[data-secret-layer]')]
    const onScreen = layers.filter((layer) => !layer.closest('[inert]'))
    if (layers.length > 0 && onScreen.length === 0) return false
    if (entries.interrupted) return true
    return !(target instanceof Node && onScreen.some((layer) => layer.contains(target)))
  }
}

/** A key pressed for a secret stays its own until it is released, as a held Enter. */
function useHeldKey(): (event: Event) => boolean {
  const entries = useSecretEntryStore()
  let pressed = ''
  return (event) => {
    if (!(event instanceof KeyboardEvent)) return false
    const key = event.code || event.key
    const isOld = !entries.held && key === pressed
    if (event.type === 'keydown' && entries.held) pressed = key
    if (event.type === 'keyup' && key === pressed) pressed = ''
    return isOld
  }
}

/** Fields count when pressed, before they take the focus; buttons when clicked. */
function isPick({ type, target }: Event): boolean {
  const wanted = type === 'pointerdown' ? textFields : controls
  return target instanceof Element && target.closest(wanted) !== null
}

function listenOn(target: Window, names: readonly string[], listener: (event: Event) => void) {
  for (const name of names) target.addEventListener(name, listener, true)
  onScopeDispose(() => {
    for (const name of names) target.removeEventListener(name, listener, true)
  })
}

/**
 * The one place that decides where keys go while a secret is asked for, and
 * after its dialog left without an answer: to the dialog, or nowhere, wherever
 * the focus is. Then only the pointer, on a control, opens the keyboard again.
 * Mounted once for the window. No dialog calls it (issue #5).
 *
 * @example useSecretKeyboardGuard()
 */
export function useSecretKeyboardGuard(target: Window = window): void {
  const entries = useSecretEntryStore()
  const isMisplaced = useKeyOwnership()
  const isHeldKey = useHeldKey()
  listenOn(target, keyboardEvents, (event) => {
    if (event.type === 'keydown') entries.noteKey()
    const isOld = isHeldKey(event)
    if (!isMisplaced(event.target)) return isOld ? swallow(event) : undefined
    swallow(event)
    blurField(event.target)
  })
  listenOn(target, ['pointerdown', 'click'], (event) => {
    if (event.type === 'pointerdown') entries.notePointer()
    if (isPick(event)) entries.acknowledge()
  })
  listenOn(target, ['focusin'], ({ target: focused }) => {
    if (isMisplaced(focused)) blurField(focused)
  })
}
