import { type Ref, ref } from 'vue'

/** What a handle does with the width of the panel on its right. */
export interface WidthDragTarget {
  /** How wide the panel is on screen now, which a small window can keep under its width. */
  shownWidth(): number
  resize(pixels: number): void
  /** The user is done with one change. */
  done(): void
}

/** The listeners of a handle that is dragged or moved by keys. */
export interface WidthDrag {
  isDragging: Ref<boolean>
  onHandleDown(event: PointerEvent): void
  onHandleMove(event: PointerEvent): void
  onHandleUp(): void
  onHandleKey(event: KeyboardEvent): void
}

const keyStep = 16
const keySteps: Partial<Record<string, number>> = { ArrowLeft: keyStep, ArrowRight: -keyStep }

/**
 * Lets the user change the width of a panel by its left edge, with the pointer or with
 * the left and right arrows.
 *
 * @example const drag = useWidthDrag({ shownWidth, resize, done })
 */
export function useWidthDrag(target: WidthDragTarget): WidthDrag {
  const isDragging = ref(false)
  let start = { x: 0, width: 0 }
  return {
    isDragging,
    onHandleDown: (event) => {
      if (event.button !== 0) return
      start = { x: event.clientX, width: target.shownWidth() }
      isDragging.value = true
      // The pointer goes over the terminal, which would take the moves.
      if (event.target instanceof Element) event.target.setPointerCapture(event.pointerId)
    },
    onHandleMove: (event) => {
      if (isDragging.value) target.resize(start.width + start.x - event.clientX)
    },
    onHandleUp: () => {
      if (!isDragging.value) return
      isDragging.value = false
      target.done()
    },
    onHandleKey: (event) => {
      const step = keySteps[event.key]
      if (!step) return
      event.preventDefault()
      target.resize(target.shownWidth() + step)
      target.done()
    },
  }
}
