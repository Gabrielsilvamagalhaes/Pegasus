import { onBeforeUnmount, onMounted, type Ref, watch } from 'vue'
import { createFrameLoop, type FrameClock, type FrameLoop } from '../../services/glass/frameLoop'
import type { CreateGlassPainter } from '../../services/glass/glassPainter'
import { createGlassStage, type GlassStage } from '../../services/glass/glassStage'
import { placeThumbs } from '../../services/glass/slidingMarks'
import { paintWallpaper, wallpaperNumbers } from '../../services/glass/wallpapers'
import { redGreenBlue } from '../../services/themes/hexColor'
import { isLightTheme } from '../../services/themes/themeTones'
import type { GlassEffort, GlassLook } from '../../types/glass/glassLook'
import type { Theme } from '../../types/themes/theme'
import { type GlassPointer, useGlassPointer } from './useGlassPointer'

/** What the glass of the window needs. */
export interface LiquidGlassOptions {
  ground: Readonly<Ref<HTMLCanvasElement | null>>
  ghost: Readonly<Ref<HTMLCanvasElement | null>>
  theme: () => Theme
  look: () => GlassLook
  /** How much of it this computer draws, said at the start and when it changes. */
  onEffort(effort: GlassEffort): void
  createPainter: CreateGlassPainter
  clock: FrameClock
  /** Says in styles/glass.css whether the panes are drawn here or by it. */
  root: HTMLElement
}

/** Where the wallpaper starts: its waves are well apart there. */
const startTime = 3
/** A click so long ago that its wave is over. */
const noRipple = [0, 0, 9] as const
const finest = 1.5
const coarse = 0.75

/** The bend that is as much as real glass seems to. */
const realBend = 60

function prefers(what: string): boolean {
  return window.matchMedia(`(prefers-reduced-${what}: reduce)`).matches
}

/** Wakes the loop for all that moves or changes panes without telling it. */
function watchWindow(loop: FrameLoop, onChange: () => void): () => void {
  const wakeForStyles = () => loop.wake(700)
  const moves = ['transitionrun', 'animationstart', 'close', 'resize', 'focus'] as const
  for (const name of moves) window.addEventListener(name, wakeForStyles, true)
  const choices = new MutationObserver(onChange)
  choices.observe(document.body, {
    subtree: true,
    childList: true,
    attributeFilter: ['aria-pressed', 'aria-selected', 'class', 'inert', 'open'],
  })
  return () => {
    for (const name of moves) window.removeEventListener(name, wakeForStyles, true)
    choices.disconnect()
  }
}

function isMotionOff(motion: GlassLook['motion']): boolean {
  return motion === 'off' || prefers('motion')
}

function moodOf(
  { theme, look }: LiquidGlassOptions,
  pointer: GlassPointer,
  time: number,
  effort: GlassEffort,
) {
  const { tint, bend, motion, wallpaper } = look()
  const ratio = Math.min(window.devicePixelRatio || 1, effort === 'full' ? finest : coarse)
  return {
    isLight: isLightTheme(theme()),
    ground: redGreenBlue(theme().window.surface),
    waves: wallpaperNumbers(wallpaper),
    tint: tint / 100,
    bend: bend / realBend,
    pointer: pointer.light(),
    ripple: isMotionOff(motion) ? noRipple : pointer.ripple(),
    time,
    isStill: isMotionOff(motion) || pointer.isDragging(),
    isCalm: motion === 'calm',
    origin: pointer.origin(),
    ratio,
  }
}

/**
 * Draws the window as liquid glass while the component is there. It rests when nothing
 * moves, draws less on a computer that cannot keep up, and leaves the glass to
 * styles/glass.css on one that still cannot.
 *
 * @example useLiquidGlass({ ground, ghost, theme, look, createPainter, clock, root, onEffort })
 */
export function useLiquidGlass(options: LiquidGlassOptions): void {
  const { root, clock, theme, look, createPainter, onEffort } = options
  let stage: GlassStage | null = null
  let effort: GlassEffort = 'full'
  let time = startTime
  let isChanged = true
  let isResized = false

  const drifts = () =>
    stage !== null &&
    effort === 'full' &&
    look().drifts &&
    !isMotionOff(look().motion) &&
    document.hasFocus()

  function draw(seconds: number): boolean {
    // Here and not at each change: it measures, and the output of a terminal changes much.
    if (isChanged || pointer.isDragging()) placeThumbs(document)
    isChanged = false
    if (!stage) return false
    pointer.advance(seconds)
    if (drifts()) time += look().motion === 'calm' ? seconds / 2 : seconds
    const mood = moodOf(options, pointer, time, effort)
    // The panes would run after the edge of the window.
    if (isResized) mood.isStill = true
    // styles/opening.css moves them, and the panes go along.
    if (root.dataset.opening) mood.isStill = true
    isResized = false
    return stage.draw(mood, seconds) || root.dataset.opening !== undefined
  }

  function endStage(): void {
    const ended = stage
    // First: to dispose of it takes the drawing back too, which ends a stage.
    stage = null
    ended?.dispose()
    root.dataset.glassDrawn = 'false'
    onEffort('none')
  }

  function onSlow(): void {
    if (effort === 'none') return
    effort = effort === 'full' ? 'less' : 'none'
    console.info(JSON.stringify({ event: 'glass_effort_lowered', effort }))
    if (effort === 'none') endStage()
    else onEffort(effort)
  }

  const loop = createFrameLoop({ clock, draw, drifts, onSlow })
  const pointer = useGlassPointer(loop.wake)
  let stopWatching: (() => void) | undefined

  function begin(): void {
    const [ground, ghost] = [options.ground.value, options.ghost.value]
    if (!ground || !ghost || effort === 'none' || prefers('transparency')) {
      onEffort('none')
      return
    }
    stage = createGlassStage({ ground, ghost }, createPainter)
    root.dataset.glassDrawn = String(stage !== null)
    onEffort(stage ? effort : 'none')
    loop.wake(1000)
  }

  watch(theme, () => loop.wake(0))
  watch(
    look,
    ({ wallpaper, motion }) => {
      paintWallpaper(root, wallpaper)
      // For what styles/glassMotion.css moves.
      root.dataset.glassMotion = motion
      loop.wake(0)
    },
    { immediate: true },
  )

  function onResize(): void {
    isResized = true
    isChanged = true
    loop.wake(0)
  }

  onMounted(() => {
    window.addEventListener('resize', onResize)
    // The card can take the drawing back, as after the computer slept.
    options.ground.value?.addEventListener('webglcontextlost', (event) => {
      event.preventDefault()
      if (stage) endStage()
    })
    options.ground.value?.addEventListener('webglcontextrestored', begin)
    stopWatching = watchWindow(loop, () => {
      isChanged = true
      loop.wake(0)
    })
    begin()
    loop.wake(0)
  })
  onBeforeUnmount(() => {
    window.removeEventListener('resize', onResize)
    loop.stop()
    stopWatching?.()
    endStage()
    delete root.dataset.glassDrawn
    delete root.dataset.glassMotion
  })
}
