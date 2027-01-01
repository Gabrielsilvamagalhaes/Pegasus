import { onScopeDispose, type Ref, watch } from 'vue'
import { edgeScroll, landingAt } from '../../services/tabs/tabOrder'
import { useTabDragStore } from '../../stores/tabs/useTabDragStore'
import { useTabListStore } from '../../stores/tabs/useTabListStore'

/** How far outside the list a tab still lands in it, at its first or its last place. */
const reach = 30

function isInside(box: DOMRect, x: number, y: number, margin = 0): boolean {
  if (!box.width) return false
  return x >= box.left && x <= box.right && y >= box.top - margin && y <= box.bottom + margin
}

/** Calls `step` in each frame until it says that it is done. */
function useFrames(step: () => boolean) {
  let frame = 0
  function run(): void {
    frame = step() ? requestAnimationFrame(run) : 0
  }
  const stop = () => {
    cancelAnimationFrame(frame)
    frame = 0
  }
  onScopeDispose(stop)
  return {
    start: () => {
      if (!frame) frame = requestAnimationFrame(run)
    },
    stop,
  }
}

/**
 * Says where in the list the dragged tab would land, and scrolls a long list while the tab is
 * held at an edge. Each child of `list` is one entry.
 *
 * @example useListLanding(useTemplateRef('list'))
 */
export function useListLanding(list: Readonly<Ref<HTMLElement | null>>): void {
  const drag = useTabDragStore()
  const entries = useTabListStore()

  function landingOf(element: HTMLElement): number | null {
    const { dragged } = drag
    if (!dragged || !isInside(element.getBoundingClientRect(), dragged.x, dragged.y, reach)) {
      return null
    }
    const rows = [...element.children].map((row) => row.getBoundingClientRect())
    const landing = landingAt(rows, dragged.y)
    const from = entries.indexOf(dragged.key)
    // Before itself or before the next one is where it is.
    const isThere = dragged.handle === 'row' && (landing === from || landing === from + 1)
    return isThere ? null : landing
  }

  function update(): void {
    const element = list.value
    const sidebar = element?.closest('[data-region=sidebar]') ?? element
    const { dragged } = drag
    drag.isOverSidebar =
      dragged !== null &&
      sidebar !== null &&
      isInside(sidebar.getBoundingClientRect(), dragged.x, dragged.y)
    drag.landing = element && drag.isOverSidebar ? landingOf(element) : null
  }

  const scrolling = useFrames(() => {
    const element = list.value
    const { dragged } = drag
    if (!element || !dragged || !drag.isOverSidebar) return false
    const box = element.getBoundingClientRect()
    const before = element.scrollTop
    if (isInside(box, dragged.x, dragged.y, reach)) element.scrollTop += edgeScroll(box, dragged.y)
    if (element.scrollTop === before) return false
    update()
    return true
  })

  // Sync: the user can let go of the tab before the next update.
  watch(
    () => drag.dragged,
    (dragged) => {
      update()
      if (dragged) scrolling.start()
      else scrolling.stop()
    },
    { flush: 'sync' },
  )
}
