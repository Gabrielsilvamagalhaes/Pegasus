import { type ComputedRef, computed, onScopeDispose, type Ref, ref, watch } from 'vue'

/** The rows on screen, as a part of all of them. */
export interface RowWindow {
  /** The first row to draw, and the one after the last. */
  first: ComputedRef<number>
  end: ComputedRef<number>
  onScroll(): void
  /** Scrolls just as much as it takes to see a row whole. */
  scrollToRow(index: number): void
}

/** Drawn beyond both ends, so that a quick scroll shows no gap. */
const spare = 12
/** Taken for a list whose height is not known, as before it is on screen. */
const leastHeight = 400

/**
 * Keeps a list of thousands of rows quick: only those in sight are drawn. All rows have
 * the same height.
 *
 * @example const { first, end, onScroll } = useRowWindow(list, () => rows.length, 26)
 */
export function useRowWindow(
  list: Readonly<Ref<HTMLElement | null>>,
  count: () => number,
  rowHeight: number,
): RowWindow {
  const top = ref(0)
  const height = ref(leastHeight)
  const onScroll = () => {
    top.value = list.value?.scrollTop ?? 0
  }
  const observer = new ResizeObserver(() => {
    height.value = Math.max(list.value?.clientHeight ?? 0, leastHeight)
  })
  watch(
    list,
    (now, before) => {
      if (before) observer.unobserve(before)
      if (now) observer.observe(now)
    },
    { immediate: true },
  )
  onScopeDispose(() => observer.disconnect())
  return {
    first: computed(() =>
      Math.max(0, Math.min(Math.floor(top.value / rowHeight), count()) - spare),
    ),
    end: computed(() =>
      Math.min(count(), Math.ceil((top.value + height.value) / rowHeight) + spare),
    ),
    onScroll,
    scrollToRow: (index) => {
      const element = list.value
      if (!element) return
      const start = index * rowHeight
      const lowest = start + rowHeight - element.clientHeight
      if (element.scrollTop > start) element.scrollTop = start
      else if (element.scrollTop < lowest) element.scrollTop = lowest
      onScroll()
    },
  }
}
