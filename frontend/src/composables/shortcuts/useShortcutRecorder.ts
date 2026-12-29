import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { heldModifiers, keysOf } from '../../services/shortcuts/keyCombination'
import {
  type ShortcutVerdict,
  type VerdictWeight,
  verdictOf,
  weightOf,
} from '../../services/shortcuts/shortcutVerdict'
import type { KeyCombination, ShortcutBindings, ShortcutSlot } from '../../types/shortcuts/shortcut'

/** What the recorder made of a key: whether it is over, and how. */
export type RecorderStep = 'recording' | 'left' | 'save' | 'cancel'

/** The keys as the user presses them for one slot. */
export interface ShortcutRecorder {
  /** The keys to show: those that are held, or the whole combination once it is there. */
  keys: ComputedRef<readonly string[]>
  combination: ComputedRef<KeyCombination | null>
  /** What saving the combination means, null until there is one. */
  verdict: ComputedRef<ShortcutVerdict | null>
  weight: ComputedRef<VerdictWeight | null>
  canSave: ComputedRef<boolean>
  press(event: KeyboardEvent): RecorderStep
  release(event: KeyboardEvent): void
  /** Forgets what is held, for when the keys go somewhere else. */
  letGo(): void
}

/** WebKitGTK tells of a modifier from the next key on, so its own key counts too. */
function heldAfter(event: KeyboardEvent, isDown: boolean): string[] {
  const { key, ctrlKey, altKey, shiftKey } = event
  return heldModifiers({
    ctrlKey: key === 'Control' ? isDown : ctrlKey,
    altKey: key === 'Alt' ? isDown : altKey,
    shiftKey: key === 'Shift' ? isDown : shiftKey,
  })
}

function isAlone({ ctrlKey, altKey, shiftKey, metaKey }: KeyboardEvent): boolean {
  return !ctrlKey && !altKey && !shiftKey && !metaKey
}

/** Keys that control the recorder. Tab goes on to its buttons, unless it can be chosen. */
function controlOf(event: KeyboardEvent, slot: ShortcutSlot): RecorderStep | null {
  if (event.key === 'Tab' && slot.action !== 'takeSuggestion') {
    return event.ctrlKey || event.altKey ? null : 'left'
  }
  if (!isAlone(event)) return null
  if (event.key === 'Escape') return 'cancel'
  return event.key === 'Enter' ? 'save' : null
}

function useRecordedKeys(): {
  held: Ref<string[]>
  complete: ShallowRef<string[] | null>
} {
  return { held: ref<string[]>([]), complete: shallowRef<string[] | null>(null) }
}

/**
 * Reads a new combination from the keyboard and judges it while the user presses it.
 *
 * @example const recorder = useShortcutRecorder(slot, () => store.bindings)
 */
export function useShortcutRecorder(
  slot: ShortcutSlot,
  bindings: () => ShortcutBindings,
): ShortcutRecorder {
  const { held, complete } = useRecordedKeys()
  const combination = computed(() => complete.value?.join('+') ?? null)
  const verdict = computed(() =>
    combination.value ? verdictOf(bindings(), slot, combination.value) : null,
  )
  const weight = computed(() => (verdict.value ? weightOf(verdict.value) : null))
  return {
    keys: computed(() => complete.value ?? held.value),
    combination,
    verdict,
    weight,
    canSave: computed(() => weight.value === 'good' || weight.value === 'warning'),
    press: (event) => {
      const control = controlOf(event, slot)
      if (control === 'left') return control
      event.preventDefault()
      event.stopPropagation()
      if (control) return control
      if (!event.repeat) {
        complete.value = keysOf(event)
        held.value = heldAfter(event, true)
      }
      return 'recording'
    },
    release: (event) => {
      event.preventDefault()
      held.value = heldAfter(event, false)
    },
    letGo: () => {
      held.value = []
    },
  }
}
