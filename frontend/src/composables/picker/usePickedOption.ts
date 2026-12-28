import { type ComputedRef, computed, ref, watch } from 'vue'
import type { PickerOption } from '../../types/picker/pickerOption'

/** Which option Enter picks, and the keys that change it. */
export interface PickedOption {
  /** Null when there is nothing to pick. */
  current: ComputedRef<PickerOption | null>
  pointAt(option: PickerOption): void
  /** Handles Up, Down and Enter. The other keys stay with the field. */
  onKeydown(event: KeyboardEvent): void
}

const steps: Partial<Record<string, 1 | -1>> = { ArrowDown: 1, ArrowUp: -1 }

/**
 * Lets the keyboard choose among `options` while the focus stays in the search field.
 * Another list starts again at its first option.
 *
 * @example const { current, onKeydown } = usePickedOption(() => props.options, pick, () => {})
 */
export function usePickedOption(
  options: () => readonly PickerOption[],
  pick: (option: PickerOption) => void,
  submitEmpty: () => void,
): PickedOption {
  const index = ref(0)
  const current = computed(() => options()[index.value] ?? null)
  watch(
    () =>
      options()
        .map((option) => option.key)
        .join('\n'),
    () => {
      index.value = 0
    },
  )
  return {
    current,
    pointAt: (option) => {
      index.value = options().indexOf(option)
    },
    onKeydown: (event) => {
      // An input method uses these keys to compose a character.
      if (event.isComposing) return
      const step = steps[event.key]
      if (!step && event.key !== 'Enter') return
      event.preventDefault()
      if (step) index.value = wrapped(index.value + step, options().length)
      // A held Enter must not pick again in what the first one opened.
      else if (!event.repeat) current.value ? pick(current.value) : submitEmpty()
    },
  }
}

function wrapped(index: number, length: number): number {
  return length ? (index + length) % length : 0
}
