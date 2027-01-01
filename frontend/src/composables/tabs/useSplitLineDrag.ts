import { type Ref, ref } from 'vue'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import type { SplitLine } from '../../types/tabs/split'

/** The least width and height a drag leaves to a terminal, in pixels. */
const leastWidth = 220
const leastHeight = 110
/** In a small window both sides get nearly the same at least. */
const mostLeast = 0.45
const keyStep = 0.03

/** The listeners of a line between two terminals. */
export interface SplitLineDrag {
  isDragging: Ref<boolean>
  onLineDown(event: PointerEvent): void
  onLineMove(event: PointerEvent): void
  onLineUp(): void
  onLineKey(event: KeyboardEvent): void
  onLineDoubleClick(): void
}

const keySteps: Record<SplitLine['way'], Partial<Record<string, number>>> = {
  row: { ArrowLeft: -keyStep, ArrowRight: keyStep },
  column: { ArrowUp: -keyStep, ArrowDown: keyStep },
}

/** Keeps a share from leaving one of the sides, which are `size` pixels together, too small. */
function keptShare(way: SplitLine['way'], share: number, size: number): number {
  const least = Math.min(mostLeast, (way === 'row' ? leastWidth : leastHeight) / size)
  return Math.min(1 - least, Math.max(least, share))
}

/**
 * Lets the user move the line between two parts of a split. `area` is the element that the
 * boxes of the split are parts of.
 *
 * @example const { onLineDown } = useSplitLineDrag(() => props.line, () => area.value)
 */
export function useSplitLineDrag(
  line: () => SplitLine,
  area: () => HTMLElement | null,
): SplitLineDrag {
  const split = useSplitStore()
  const isDragging = ref(false)
  function moveTo(shareIn: (start: number, size: number) => number): void {
    const whole = area()?.getBoundingClientRect()
    if (!whole) return
    const { path, way, box } = line()
    const [start, size] =
      way === 'row'
        ? [whole.left + box.left * whole.width, box.width * whole.width]
        : [whole.top + box.top * whole.height, box.height * whole.height]
    if (size > 0) split.resize(path, keptShare(way, shareIn(start, size), size))
  }
  return {
    isDragging,
    onLineDown: (event) => {
      if (event.button !== 0) return
      isDragging.value = true
      // The pointer goes over the terminals, which would take the moves.
      if (event.target instanceof Element) event.target.setPointerCapture(event.pointerId)
    },
    onLineMove: ({ clientX, clientY }) => {
      if (!isDragging.value) return
      const at = line().way === 'row' ? clientX : clientY
      moveTo((start, size) => (at - start) / size)
    },
    onLineUp: () => {
      isDragging.value = false
    },
    onLineKey: (event) => {
      const step = keySteps[line().way][event.key]
      if (!step) return
      event.preventDefault()
      moveTo(() => line().share + step)
    },
    onLineDoubleClick: () => split.resize(line().path, 0.5),
  }
}
