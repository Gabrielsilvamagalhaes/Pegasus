import { onBeforeUnmount, onMounted, type Ref, ref } from 'vue'

/** The end of a box can be off by a fraction of a pixel when the page is zoomed. */
const roundingPixels = 2

function isEndInView({ clientHeight, scrollHeight, scrollTop }: HTMLElement): boolean {
  return clientHeight > 0 && scrollTop + clientHeight >= scrollHeight - roundingPixels
}

/**
 * Tells whether the end of what a scrolling box holds was in view, at once for a
 * text that fits. It stays true, so the user can go back to read it again.
 *
 * @example const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'))
 */
export function useSeenToEnd(box: Readonly<Ref<HTMLElement | null>>): Readonly<Ref<boolean>> {
  const seen = ref(false)
  function look(): void {
    if (box.value && isEndInView(box.value)) seen.value = true
  }
  // Also after the window changed its size or the tab was drawn.
  const resizes = new ResizeObserver(look)
  onMounted(() => {
    look()
    box.value?.addEventListener('scroll', look)
    if (box.value) resizes.observe(box.value)
  })
  onBeforeUnmount(() => {
    box.value?.removeEventListener('scroll', look)
    resizes.disconnect()
  })
  return seen
}
