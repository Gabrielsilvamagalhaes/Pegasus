import { onMounted, onScopeDispose, type Ref, watch } from 'vue'

/** Rounding of the browser and a last line half in view still count as the end. */
const tolerance = 24

/**
 * Keeps a list that grows at its end in view while the user is there. Whoever scrolled
 * up to read stays where they are. The returned function goes to the end again.
 *
 * @example const goToEnd = useStickToEnd(useTemplateRef('log'), () => chat.value?.revision)
 */
export function useStickToEnd(
  list: Readonly<Ref<HTMLElement | null>>,
  growth: () => unknown,
): () => void {
  let isAtEnd = true
  const goToEnd = () => {
    isAtEnd = true
    if (list.value) list.value.scrollTop = list.value.scrollHeight
  }
  const follow = () => {
    if (isAtEnd) goToEnd()
  }
  const onScroll = () => {
    if (!list.value) return
    const { scrollHeight, scrollTop, clientHeight } = list.value
    isAtEnd = scrollHeight - scrollTop - clientHeight <= tolerance
  }
  // A panel that gets narrower or lower moves the end away without a scroll.
  const sizes = new ResizeObserver(follow)
  onMounted(() => {
    if (!list.value) return
    list.value.addEventListener('scroll', onScroll, { passive: true })
    sizes.observe(list.value)
    goToEnd()
  })
  watch(growth, follow, { flush: 'post' })
  onScopeDispose(() => sizes.disconnect())
  return goToEnd
}
