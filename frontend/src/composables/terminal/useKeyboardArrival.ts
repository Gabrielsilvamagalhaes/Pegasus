import { onScopeDispose, watch } from 'vue'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'

/**
 * Gives the keyboard to a terminal that appears. The dialog of a password it takes the place
 * of lets go of the keyboard only a moment later, and until then `useSecretKeyboardGuard`
 * takes the focus from any terminal. A dialog that left without an answer gives it to none:
 * then the user points at the terminal.
 *
 * @example const arrive = useKeyboardArrival(focusIfMine); onMounted(arrive)
 */
export function useKeyboardArrival(focus: () => void): () => void {
  const entries = useSecretEntryStore()
  let stop = (): void => {}
  onScopeDispose(() => stop())
  return () => {
    if (!entries.held) {
      focus()
      return
    }
    stop = watch(
      () => [entries.held, entries.interrupted],
      ([held, interrupted]) => {
        if (held && !interrupted) return
        stop()
        if (!interrupted) focus()
      },
    )
  }
}
