import { watch } from 'vue'
import { useTabStore } from '../../stores/tabs/useTabStore'

/**
 * Closes the editor when the user picks a tab or a new connection, which it would cover.
 * With something typed it stays: only Save or Cancel decides about that.
 *
 * @example useLeftUntouched(() => isTouched.value, () => emit('close'))
 */
export function useLeftUntouched(isTouched: () => boolean, close: () => void): void {
  const tabs = useTabStore()
  watch(
    () => tabs.selections,
    () => {
      if (!isTouched()) close()
    },
  )
}
