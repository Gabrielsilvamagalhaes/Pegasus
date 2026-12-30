import { onBeforeUnmount } from 'vue'
import { lightRow } from '../../services/glass/slidingMarks'
import type { GlassRect, GlassScene } from '../../types/glass/glassPane'

/** What the pointer does to the glass. */
export interface GlassPointer {
  /** Moves the light towards the pointer and the wave of a click outwards. */
  advance(seconds: number): void
  light(): GlassScene['pointer']
  ripple(): GlassScene['ripple']
  /** What was clicked a moment ago, for a menu to grow out of. */
  origin(): GlassRect | null
  isDragging(): boolean
}

type Point = [x: number, y: number, strength: number]

/** Seconds in which a click still explains what opens. */
const clickLasts = 0.6

function clickedRect({ target, button, clientX: x, clientY: y }: PointerEvent): GlassRect {
  const clicked = button === 0 && target instanceof Element ? target.closest('button') : null
  const { left, top, width, height } = clicked?.getBoundingClientRect() ?? {
    left: x - 6,
    top: y - 6,
    width: 12,
    height: 12,
  }
  return { x: left, y: top, width, height }
}

/** Follows events of the window for as long as the component is there. */
function listen(
  events: Partial<{ [Name in keyof WindowEventMap]: (event: WindowEventMap[Name]) => void }>,
) {
  const all = Object.entries(events) as [string, EventListener][]
  // Before a component can stop them.
  for (const [name, listener] of all) window.addEventListener(name, listener, true)
  onBeforeUnmount(() => {
    for (const [name, listener] of all) window.removeEventListener(name, listener, true)
  })
}

/**
 * Follows the pointer. `wake` is called when it changes something that is drawn.
 *
 * @example const pointer = useGlassPointer((ms) => loop.wake(ms))
 */
export function useGlassPointer(wake: (milliseconds: number) => void): GlassPointer {
  let light: Point = [0, 0, 0]
  let goal: Point = [0, 0, 0]
  let ripple: Point = [0, 0, 9]
  let clicked: GlassRect | null = null
  let isDragging = false

  listen({
    pointermove: ({ clientX, clientY, target, buttons }) => {
      goal = [clientX, clientY, 1]
      isDragging = buttons !== 0
      lightRow(document, target instanceof Element ? target : null)
      wake(400)
    },
    pointerdown: (event) => {
      ripple = [event.clientX, event.clientY, 0]
      clicked = clickedRect(event)
      wake(1600)
    },
    pointerup: () => {
      isDragging = false
    },
    pointerout: ({ relatedTarget }) => {
      if (relatedTarget) return
      goal = [goal[0], goal[1], 0]
      lightRow(document, null)
      wake(500)
    },
  })

  return {
    advance: (seconds) => {
      const share = 1 - Math.exp(-seconds * 11)
      light = light.map((value, at) => value + ((goal[at] ?? 0) - value) * share) as Point
      ripple[2] += seconds
    },
    light: () => light,
    ripple: () => ripple,
    origin: () => (ripple[2] < clickLasts ? clicked : null),
    isDragging: () => isDragging,
  }
}
