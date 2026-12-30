import { onBeforeUnmount, onMounted, type Ref, watch } from 'vue'
import { createFrameLoop, type FrameClock, type FrameLoop } from '../../services/glass/frameLoop'
import type { CreateGlassPainter } from '../../services/glass/glassPainter'
import { createGlassStage, type GlassStage } from '../../services/glass/glassStage'
import { placeThumbs } from '../../services/glass/slidingMarks'
import { redGreenBlue } from '../../services/themes/hexColor'
import { isLightTheme } from '../../services/themes/themeTones'
import type { Theme } from '../../types/themes/theme'
import { type GlassPointer, useGlassPointer } from './useGlassPointer'

/** What the glass of the window needs. */
export interface LiquidGlassOptions {
  ground: Readonly<Ref<HTMLCanvasElement | null>>
  ghost: Readonly<Ref<HTMLCanvasElement | null>>
  theme: () => Theme
  createPainter: CreateGlassPainter
  clock: FrameClock
  /** Says in styles/glass.css whether the panes are drawn here or by it. */
  root: HTMLElement
}

/** Where the wallpaper starts: its waves are well apart there. */
const startTime = 3
const finest = 1.5
const coarse = 0.75

/** What the computer can draw: all of it, less of it, or nothing. */
type Effort = 'full' | 'less' | 'none'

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

function moodOf(theme: Theme, pointer: GlassPointer, time: number, effort: Effort) {
  const ratio = Math.min(window.devicePixelRatio || 1, effort === 'full' ? finest : coarse)
  return {
    isLight: isLightTheme(theme),
    ground: redGreenBlue(theme.window.surface),
    pointer: pointer.light(),
    ripple: pointer.ripple(),
    time,
    isStill: prefers('motion') || pointer.isDragging(),
    origin: pointer.origin(),
    ratio,
  }
}

/**
 * Draws the window as liquid glass while the component is there. It rests when nothing
 * moves, draws less on a computer that cannot keep up, and leaves the glass to
 * styles/glass.css on one that still cannot.
 *
 * @example useLiquidGlass({ ground, ghost, theme: () => store.shown, createPainter, clock, root })
 */
export function useLiquidGlass(options: LiquidGlassOptions): void {
  const { root, clock, theme, createPainter } = options
  let stage: GlassStage | null = null
  let effort: Effort = 'full'
  let time = startTime
  let isChanged = true
  let isResized = false

  const drifts = () =>
    stage !== null && effort === 'full' && document.hasFocus() && !prefers('motion')

  function draw(seconds: number): boolean {
    // Here and not at each change: it measures, and the output of a terminal changes much.
    if (isChanged || pointer.isDragging()) placeThumbs(document)
    isChanged = false
    if (!stage) return false
    pointer.advance(seconds)
    if (drifts()) time += seconds
    const mood = moodOf(theme(), pointer, time, effort)
    // The panes would run after the edge of the window.
    if (isResized) mood.isStill = true
    isResized = false
    return stage.draw(mood, seconds)
  }

  function endStage(): void {
    const ended = stage
    // First: to dispose of it takes the drawing back too, which ends a stage.
    stage = null
    ended?.dispose()
    root.dataset.glassDrawn = 'false'
  }

  function onSlow(): void {
    effort = effort === 'full' ? 'less' : 'none'
    console.info(JSON.stringify({ event: 'glass_effort_lowered', effort }))
    if (effort === 'none') endStage()
  }

  const loop = createFrameLoop({ clock, draw, drifts, onSlow })
  const pointer = useGlassPointer(loop.wake)
  let stopWatching: (() => void) | undefined

  function begin(): void {
    const [ground, ghost] = [options.ground.value, options.ghost.value]
    if (!ground || !ghost || effort === 'none' || prefers('transparency')) return
    stage = createGlassStage({ ground, ghost }, createPainter)
    root.dataset.glassDrawn = String(stage !== null)
    loop.wake(1000)
  }

  watch(theme, () => loop.wake(0))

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
  })
}
