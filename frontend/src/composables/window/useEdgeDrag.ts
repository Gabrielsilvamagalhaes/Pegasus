import { type Ref, ref } from 'vue'

/** What a handle does with the size of the panel that it is an edge of. */
export interface EdgeDragTarget {
  /** How large the panel is on screen now, which a small window can keep under its size. */
  shownSize(): number
  resize(pixels: number): void
  /** The user is done with one change. */
  done(): void
}

/** The listeners of a handle that is dragged or moved by keys. */
export interface EdgeDrag {
  isDragging: Ref<boolean>
  onHandleDown(event: PointerEvent): void
  onHandleMove(event: PointerEvent): void
  onHandleUp(): void
  onHandleKey(event: KeyboardEvent): void
}

/** The edge of the panel that has the handle. */
export type DraggedEdge = 'left' | 'bottom'

const keyStep = 16
const keySteps: Record<DraggedEdge, Partial<Record<string, number>>> = {
  left: { ArrowLeft: keyStep, ArrowRight: -keyStep },
  bottom: { ArrowUp: -keyStep, ArrowDown: keyStep },
}

/** How large the panel would be, were it to start where the pointer is. */
function reachOf(edge: DraggedEdge, event: PointerEvent): number {
  return edge === 'left' ? -event.clientX : event.clientY
}

/**
 * Lets the user change the size of a panel by one of its edges, with the pointer or with
 * the two arrows that move that edge.
 *
 * @example const drag = useEdgeDrag('bottom', { shownSize, resize, done })
 */
export function useEdgeDrag(edge: DraggedEdge, target: EdgeDragTarget): EdgeDrag {
  const isDragging = ref(false)
  let offset = 0
  return {
    isDragging,
    onHandleDown: (event) => {
      if (event.button !== 0) return
      offset = target.shownSize() - reachOf(edge, event)
      isDragging.value = true
      // The pointer goes over the terminal, which would take the moves.
      if (event.target instanceof Element) event.target.setPointerCapture(event.pointerId)
    },
    onHandleMove: (event) => {
      if (isDragging.value) target.resize(offset + reachOf(edge, event))
    },
    onHandleUp: () => {
      if (!isDragging.value) return
      isDragging.value = false
      target.done()
    },
    onHandleKey: (event) => {
      const step = keySteps[edge][event.key]
      if (!step) return
      event.preventDefault()
      target.resize(target.shownSize() + step)
      target.done()
    },
  }
}
