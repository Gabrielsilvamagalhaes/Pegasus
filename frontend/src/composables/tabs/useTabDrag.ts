import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabDragStore } from '../../stores/tabs/useTabDragStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { TabId } from '../../types/tabs/tab'

/** Less than this is a click by a hand that is not still. */
const leastMove = 6

/** Whether the press is on the tab itself and not on a button in it. */
function isOnTab({ target }: PointerEvent): boolean {
  const button = target instanceof Element ? target.closest('button') : null
  return !button || button.getAttribute('role') === 'tab'
}

/** Whether there is a terminal in view to put another one beside. */
function useDropPossible(): () => boolean {
  const tabs = useTabStore()
  const split = useSplitStore()
  return () => {
    const isOneAtATime = split.isAlone && !split.isEnlarged
    return tabs.activeTabId !== null && !tabs.covered && !split.isNarrow && !isOneAtATime
  }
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

/**
 * Lets the user drag a tab beside a terminal that is on screen. Call the result when the
 * pointer goes down on the tab.
 *
 * @example const onTabHold = useTabDrag(); // <TabItem @pointerdown="onTabHold($event, tab.tabId)" />
 */
export function useTabDrag(): (event: PointerEvent, tabId: TabId) => void {
  const drag = useTabDragStore()
  const split = useSplitStore()
  const isDropPossible = useDropPossible()
  return (event, tabId) => {
    // A finger scrolls the list.
    if (event.button !== 0 || event.pointerType === 'touch' || !isOnTab(event)) return
    const { clientX, clientY } = event
    followPointer({
      move: ({ clientX: x, clientY: y }) => {
        const isHeldStill = Math.hypot(x - clientX, y - clientY) < leastMove
        if (!drag.dragged && (isHeldStill || !isDropPossible())) return
        split.cancelNewPane()
        drag.dragged = { tabId, x, y }
      },
      drop: () => {
        if (drag.dragged && drag.place) split.place(tabId, drag.place)
      },
      end: () => {
        drag.dragged = null
        drag.place = null
      },
    })
  }
}
