import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { type DragHandle, useTabDragStore } from '../../stores/tabs/useTabDragStore'
import { useTabListStore } from '../../stores/tabs/useTabListStore'
import type { ListKey } from '../../types/tabs/tabList'

/** Less than this is a click by a hand that is not still. */
const leastMove = 6

/** Whether the press is on the tab itself and not on a button in it. */
function isOnTab({ target }: PointerEvent): boolean {
  const button = target instanceof Element ? target.closest('button') : null
  return !button || button.getAttribute('role') === 'tab'
}

/** What to do as the drag goes on. */
interface DragSteps {
  move(event: PointerEvent): void
  drop(): void
  end(): void
}

/** Follows the pointer until the user lets go of it. Esc gives up. */
function followPointer({ move, drop, end }: DragSteps): void {
  const listening = new AbortController()
  // Capture: the terminal keeps the events of the pointer to itself.
  const options = { signal: listening.signal, capture: true }
  function finish(): void {
    listening.abort()
    end()
  }
  window.addEventListener('pointermove', move, options)
  window.addEventListener(
    'pointerup',
    () => {
      drop()
      finish()
    },
    options,
  )
  window.addEventListener('pointercancel', finish, options)
  // Captured, the blur of every element comes by here too.
  const onBlur = ({ target }: Event) => target === window && finish()
  window.addEventListener('blur', onBlur, options)
  window.addEventListener(
    'keydown',
    (event) => {
      if (event.key !== 'Escape') return
      event.preventDefault()
      event.stopPropagation()
      finish()
    },
    options,
  )
}

/** Puts the dragged tab where it is: in the list, or beside a terminal. */
function useTabDrop(): () => void {
  const drag = useTabDragStore()
  const split = useSplitStore()
  const list = useTabListStore()
  return () => {
    const { dragged, landing, place } = drag
    if (!dragged) return
    const { key, handle } = dragged
    if (!drag.isOverSidebar) {
      if (place) split.place(key, place)
    } else if (landing !== null) {
      if (handle === 'heading') list.takeOutTo(key, landing)
      else list.moveTo(key, landing)
    }
  }
}

/**
 * Lets the user drag a tab to another place in the list, or beside a terminal that is on
 * screen. Call the result when the pointer goes down on the tab.
 *
 * @example const onTabHold = useTabDrag('row'); // <TabItem @pointerdown="onTabHold($event, tab.tabId)" />
 */
export function useTabDrag(handle: DragHandle): (event: PointerEvent, key: ListKey) => void {
  const drag = useTabDragStore()
  const split = useSplitStore()
  const drop = useTabDrop()
  return (event, key) => {
    // A finger scrolls the list.
    if (event.button !== 0 || event.pointerType === 'touch' || !isOnTab(event)) return
    const { clientX, clientY } = event
    followPointer({
      move: ({ clientX: x, clientY: y }) => {
        if (!drag.dragged && Math.hypot(x - clientX, y - clientY) < leastMove) return
        split.cancelNewPane()
        drag.dragged = { key, handle, x, y }
      },
      drop,
      end: () => {
        drag.dragged = null
        drag.place = null
      },
    })
  }
}
