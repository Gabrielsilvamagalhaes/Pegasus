import { onMounted, onUnmounted, type Ref, ref } from 'vue'

/** Long enough for a click or key press meant for what was on screen before. */
const guardMilliseconds = 700

/**
 * Tells when a dialog that appeared by itself may take an answer. Until then a
 * double click on the previous question, or typing in the terminal, would
 * answer one nobody read.
 *
 * @example const ready = useStrayInputGuard()
 */
export function useStrayInputGuard(): Readonly<Ref<boolean>> {
  const ready = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  onMounted(() => {
    timer = setTimeout(() => {
      ready.value = true
    }, guardMilliseconds)
  })
  onUnmounted(() => clearTimeout(timer))
  return ready
}
