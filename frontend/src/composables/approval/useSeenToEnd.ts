import { onBeforeUnmount, onMounted, onUpdated, type Ref, ref, watch } from 'vue'

/** The end of a box can be off by a fraction of a pixel when the page is zoomed. */
const roundingPixels = 2

function isEndInView({ clientHeight, scrollHeight, scrollTop }: HTMLElement): boolean {
  return clientHeight > 0 && scrollTop + clientHeight >= scrollHeight - roundingPixels
}

/** What a box measured when its end was looked for. */
function sizeOf({ clientWidth, clientHeight, scrollHeight }: HTMLElement): string {
  return `${clientWidth}x${clientHeight}/${scrollHeight}`
}

/**
 * Tells whether the end of what a scrolling box holds was in view of the user,
 * at once for a text that fits. It stays true, so the user can go back to read
 * it again, until the box or the text has another size. `isShown` tells whether
 * the box is on screen: nobody sees one in a tab that is not.
 *
 * @example const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'), () => props.shown)
 */
export function useSeenToEnd(
  box: Readonly<Ref<HTMLElement | null>>,
  isShown: () => boolean,
): Readonly<Ref<boolean>> {
  const seen = ref(false)
  let seenSize = ''
  function look(): void {
    if (!box.value) return
    const size = sizeOf(box.value)
    if (size !== seenSize) seen.value = false
    if (!isShown() || document.visibilityState !== 'visible' || !isEndInView(box.value)) return
    seen.value = true
    seenSize = size
  }
  const resizes = new ResizeObserver(look)
  watch(isShown, look, { flush: 'post' })
  onUpdated(look)
  onMounted(() => {
    look()
    box.value?.addEventListener('scroll', look)
    document.addEventListener('visibilitychange', look)
    if (box.value) resizes.observe(box.value)
  })
  onBeforeUnmount(() => {
    box.value?.removeEventListener('scroll', look)
    document.removeEventListener('visibilitychange', look)
    resizes.disconnect()
  })
  return seen
}
