/** Calls back before the next frame, as `window` does. */
export interface FrameClock {
  request(callback: (now: number) => void): number
  cancel(id: number): void
}

/** What a loop of frames needs. */
export interface FrameLoopOptions {
  clock: FrameClock
  /** Draws a frame, `seconds` after the last. Says whether something still moves. */
  draw(seconds: number): boolean
  /** Whether there is something to draw with nothing else going on. */
  drifts(): boolean
  /** The computer cannot keep up. Called again when it still cannot some time later. */
  onSlow(): void
}

/** Draws while something moves, and rests when nothing does. */
export interface FrameLoop {
  /** Draws once, and goes on for `milliseconds`, for what CSS moves meanwhile. */
  wake(milliseconds: number): void
  stop(): void
}

const longestStep = 0.05
/** What only drifts is drawn about 30 times a second. */
const driftGap = 30
/** Slower than about 20 frames a second is no movement but a hindrance. */
const slowGap = 50
/** One long gap, as after the window was hidden, says little about the computer. */
const longestCount = 5
const tooSlow = 40

/** Tells when frames keep coming too slowly, after about two seconds of it. */
function createPaceJudge(onSlow: () => void): (gap: number) => void {
  let slowness = 0
  return (gap) => {
    const count = gap > slowGap ? Math.min(longestCount, gap / slowGap) : -1
    slowness = Math.max(0, slowness + count)
    if (slowness < tooSlow) return
    slowness = 0
    onSlow()
  }
}

/**
 * Creates a loop that rests until it is woken.
 *
 * @example const loop = createFrameLoop({ clock, draw, drifts: () => true, onSlow }); loop.wake(0)
 */
export function createFrameLoop({ clock, draw, drifts, onSlow }: FrameLoopOptions): FrameLoop {
  const judgePace = createPaceJudge(onSlow)
  let pending = 0
  let last: number | null = null
  let awakeUntil = 0
  let wanted = 0
  let isMoving = false

  function next(): void {
    pending = clock.request(tick)
  }

  function tick(now: number): void {
    pending = 0
    if (wanted) awakeUntil = Math.max(awakeUntil, now + wanted)
    wanted = 0
    const gap = last === null ? 0 : now - last
    if (!isMoving && now > awakeUntil && gap && gap < driftGap) {
      next()
      return
    }
    if (last !== null) judgePace(gap)
    last = now
    isMoving = draw(Math.min(longestStep, gap / 1000))
    if (isMoving || now < awakeUntil || drifts()) next()
    else last = null
  }

  return {
    wake: (milliseconds) => {
      wanted = Math.max(wanted, milliseconds)
      if (!pending) next()
    },
    stop: () => clock.cancel(pending),
  }
}
