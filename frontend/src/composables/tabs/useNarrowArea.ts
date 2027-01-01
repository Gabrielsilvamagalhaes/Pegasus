import { onBeforeUnmount, onMounted, type Ref } from 'vue'
import { useSplitStore } from '../../stores/tabs/useSplitStore'

/** Under this many pixels two terminals beside each other are too narrow to work in. */
const leastWidth = 520

/**
 * Shows one terminal of a split at a time while the workspace is narrow.
 *
 * @example useNarrowArea(useTemplateRef<HTMLElement>('workspace'))
 */
export function useNarrowArea(workspace: Readonly<Ref<HTMLElement | null>>): void {
  const split = useSplitStore()
  const observer = new ResizeObserver(() => {
    const width = workspace.value?.clientWidth ?? 0
    // Without a size it is not on screen, which says nothing.
    if (width > 0) split.isNarrow = width < leastWidth
  })
  onMounted(() => {
    if (workspace.value) observer.observe(workspace.value)
  })
  onBeforeUnmount(() => observer.disconnect())
}
