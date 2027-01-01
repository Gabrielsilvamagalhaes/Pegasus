import { onBeforeUnmount, onMounted, type Ref, ref, watch } from 'vue'

/** Long enough for a click meant for what was on screen before. */
const settleMilliseconds = 700

function isWindowInUse(): boolean {
  return document.visibilityState === 'visible' && document.hasFocus()
}

/**
 * Tells whether something has been in front of the user for a moment, so that a
 * click on it is meant for it. It starts over when it comes back on screen, and
 * when the window gets the focus: the click that brings the window to the front
 * also lands on whatever the agent put there meanwhile (issue #15). It starts over at
 * another `place` too: a split that changes moves it under the pointer.
 *
 * @example const settled = useSettledOnScreen(() => props.shown)
 */
export function useSettledOnScreen(
  isShown: () => boolean,
  place: () => string = () => '',
): Readonly<Ref<boolean>> {
  const settled = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  function startOver(): void {
    clearTimeout(timer)
    settled.value = false
    if (!isShown() || !isWindowInUse()) return
    timer = setTimeout(() => {
      settled.value = true
    }, settleMilliseconds)
  }
  watch([isShown, place], startOver)
  onMounted(() => {
    startOver()
    window.addEventListener('focus', startOver)
    window.addEventListener('blur', startOver)
    document.addEventListener('visibilitychange', startOver)
  })
  onBeforeUnmount(() => {
    clearTimeout(timer)
    window.removeEventListener('focus', startOver)
    window.removeEventListener('blur', startOver)
    document.removeEventListener('visibilitychange', startOver)
  })
  return settled
}
