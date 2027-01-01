import { type ComputedRef, computed } from 'vue'
import type { Host } from '../../types/hosts/host'
import { useRestartingIndex } from '../picker/useRestartingIndex'

/** Which card Enter connects, and the keys that change it. */
export interface PickedCard {
  /** Null when there is no card. */
  current: ComputedRef<Host | null>
  pointAt(host: Host): void
  /** Handles the arrows and Enter of the search field. The other keys stay with it. */
  onKeydown(event: KeyboardEvent): void
}

/** Left and Right belong to the text until the caret is at its end. */
function isAtEnd({ target }: KeyboardEvent): boolean {
  if (!(target instanceof HTMLInputElement)) return true
  const { selectionStart, selectionEnd, value } = target
  return selectionStart === value.length && selectionEnd === value.length
}

/** Where an arrow leads, or null when the key is not for the cards. */
function placeAfter(event: KeyboardEvent, from: number, count: number, columns: number) {
  const isInLastRow = Math.floor(from / columns) === Math.floor((count - 1) / columns)
  switch (event.key) {
    case 'ArrowDown':
      return isInLastRow ? from : Math.min(from + columns, count - 1)
    case 'ArrowUp':
      return from < columns ? from : from - columns
    case 'ArrowRight':
      return isAtEnd(event) ? Math.min(from + 1, count - 1) : null
    case 'ArrowLeft':
      return isAtEnd(event) && from > 0 ? from - 1 : null
    default:
      return null
  }
}

/**
 * Lets the keyboard choose among cards in rows of `columns` while the focus stays in the
 * search field. Other hosts, or another order, start again at the first card.
 *
 * @example const { current, onKeydown } = usePickedCard(hosts, columns, connect, () => {})
 */
export function usePickedCard(
  hosts: () => readonly Host[],
  columns: () => number,
  pick: (host: Host) => void,
  submitEmpty: () => void,
): PickedCard {
  const index = useRestartingIndex(() => hosts().map((host) => host.id))
  const current = computed(() => hosts()[index.value] ?? null)
  function onEnter(event: KeyboardEvent): void {
    event.preventDefault()
    // A held Enter must not pick again in what the first one opened.
    if (!event.repeat) current.value ? pick(current.value) : submitEmpty()
  }
  return {
    current,
    pointAt: (host) => {
      index.value = hosts().indexOf(host)
    },
    onKeydown: (event) => {
      // An input method uses these keys to compose a character.
      if (event.isComposing) return
      if (event.key === 'Enter') return onEnter(event)
      if (!current.value) return
      const place = placeAfter(event, index.value, hosts().length, columns())
      if (place === null) return
      event.preventDefault()
      index.value = place
    },
  }
}
