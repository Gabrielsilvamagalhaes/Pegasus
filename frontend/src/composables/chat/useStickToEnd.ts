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
  let last = 0
  const goToEnd = () => {
    isAtEnd = true
    if (!list.value) return
    list.value.scrollTop = list.value.scrollHeight
    last = list.value.scrollTop
  }
  const follow = () => {
    if (isAtEnd) goToEnd()
  }
  const onScroll = () => {
    if (!list.value) return
    const { scrollHeight, scrollTop, clientHeight } = list.value
    const isNearEnd = scrollHeight - scrollTop - clientHeight <= tolerance
    // The event of our own scroll can come after the list got lower or longer. Only
    // somebody who went up has left the end.
    isAtEnd = isNearEnd || (isAtEnd && scrollTop >= last)
    last = scrollTop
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
