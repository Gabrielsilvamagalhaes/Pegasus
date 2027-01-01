import { onScopeDispose, type Ref, ref, watch } from 'vue'

/**
 * Follows how high an element is, in pixels, and 0 while there is none.
 *
 * @example const height = useElementHeight(useTemplateRef<HTMLElement>('card'))
 */
export function useElementHeight(
  element: Readonly<Ref<HTMLElement | null>>,
): Readonly<Ref<number>> {
  const height = ref(0)
  const measure = () => {
    height.value = element.value?.offsetHeight ?? 0
  }
  const observer = new ResizeObserver(measure)
  watch(
    element,
    (now) => {
      observer.disconnect()
      if (now) observer.observe(now)
      measure()
    },
    { immediate: true, flush: 'post' },
  )
  onScopeDispose(() => observer.disconnect())
  return height
}
