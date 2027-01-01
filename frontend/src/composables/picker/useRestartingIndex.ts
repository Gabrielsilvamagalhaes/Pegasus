import { type Ref, ref, watch } from 'vue'

/**
 * The place in a list of what the keyboard chose. It goes back to the first when the list
 * holds something else.
 *
 * @example const index = useRestartingIndex(() => options().map((option) => option.key))
 */
export function useRestartingIndex(keys: () => readonly string[]): Ref<number> {
  const index = ref(0)
  watch(
    () => keys().join('\n'),
    () => {
      index.value = 0
    },
  )
  return index
}
