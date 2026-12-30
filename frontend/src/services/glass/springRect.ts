import type { GlassRect } from '../../types/glass/glassPane'

const sides = ['x', 'y', 'width', 'height'] as const

/** A rectangle that swings to where it belongs. */
export interface SpringRect {
  now: GlassRect
  speed: GlassRect
}

const stiffness = 210
const damping = 19
/** Longer steps would throw the spring further than it was pulled. */
const longestStep = 1 / 120
/** Pixels, and pixels in a second, that nobody sees. */
const still = 0.05

/**
 * A spring that rests at `rect`.
 *
 * @example const spring = springAt(buttonRect)
 */
export function springAt(rect: GlassRect): SpringRect {
  return { now: { ...rect }, speed: { x: 0, y: 0, width: 0, height: 0 } }
}

function pull(spring: SpringRect, goal: GlassRect, seconds: number): void {
  for (const side of sides) {
    const force = stiffness * (goal[side] - spring.now[side]) - damping * spring.speed[side]
    spring.speed[side] += force * seconds
    spring.now[side] += spring.speed[side] * seconds
  }
}

/**
 * Moves the spring for `seconds`, and says whether it still moves after them.
 *
 * @example if (stepSpring(spring, menuRect, 1 / 60)) drawAgain()
 */
export function stepSpring(spring: SpringRect, goal: GlassRect, seconds: number): boolean {
  for (let left = seconds; left > 0; left -= longestStep) {
    pull(spring, goal, Math.min(left, longestStep))
  }
  const isMoving = sides.some(
    (side) =>
      Math.abs(goal[side] - spring.now[side]) > still || Math.abs(spring.speed[side]) > still,
  )
  if (!isMoving) Object.assign(spring, springAt(goal))
  return isMoving
}
