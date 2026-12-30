import type { GlassPane, GlassRect, GlassScene } from '../../types/glass/glassPane'
import type { CreateGlassPainter, GlassPainter } from './glassPainter'
import { cutsOff, drawGhost, dressElement, type PlateBrush } from './glassPlate'
import { type PaneElement, shownPanes } from './paneElements'
import { type SpringRect, springAt, stepSpring } from './springRect'

/** What the look of the glass follows, asked before each drawing. */
export interface GlassMood extends Omit<GlassScene, 'width' | 'height'> {
  /** Panes are where they belong at once: less motion is wanted, or an edge or the window is dragged. */
  isStill: boolean
  /** Panes go where they belong without swinging past it. */
  isCalm: boolean
  /** What was just clicked, which a menu grows out of. */
  origin: GlassRect | null
  /** Pixels drawn for each of the window. */
  ratio: number
}

/** All the glass of the window. */
export interface GlassStage {
  /** Draws every pane, and says whether one still moves. */
  draw(mood: GlassMood, seconds: number): boolean
  dispose(): void
}

/** The canvases that a stage draws on. */
export interface StageCanvases {
  /** Under all of the window. */
  ground: HTMLCanvasElement
  /** Over it, for what is on its way out. */
  ghost: HTMLCanvasElement
}

interface FloatingPane {
  pane: GlassPane
  origin: GlassRect
}

const ghostSeconds = 0.2

function shrunk({ x, y, width, height }: GlassRect): GlassRect {
  const [wide, high] = [width * 0.94, height * 0.94]
  return { x: x + (width - wide) / 2, y: y + (height - high) / 2, width: wide, height: high }
}

/** What cuts off its content cannot grow out of a button elsewhere. */
function originOf({ element, rect }: PaneElement, clicked: GlassRect | null): GlassRect {
  return clicked && !cutsOff(element) ? clicked : shrunk(rect)
}

function sceneOf(mood: GlassMood): GlassScene {
  const { innerWidth: width, innerHeight: height } = window
  return { ...mood, width, height }
}

/** The springs of the panes, by their elements. */
function createSwing() {
  const springs = new Map<HTMLElement, SpringRect>()
  return {
    /** Moves the panes to where their elements are now. */
    follow(shown: readonly PaneElement[], mood: GlassMood, seconds: number) {
      let isMoving = false
      const panes = shown.map((pane) => {
        const isOver = pane.kind === 'over'
        const start = isOver && !mood.isStill ? originOf(pane, mood.origin) : pane.rect
        const spring = springs.get(pane.element) ?? springAt(start)
        springs.set(pane.element, spring)
        if (mood.isStill) Object.assign(spring, springAt(pane.rect))
        else isMoving = stepSpring(spring, pane.rect, seconds, mood.isCalm) || isMoving
        return { ...pane, rect: { ...spring.now } }
      })
      return { panes, isMoving }
    },
    /** Forgets the elements that do not show, and gives them back. */
    drop(shown: readonly PaneElement[]): HTMLElement[] {
      const gone = [...springs.keys()].filter((known) => !shown.some((p) => p.element === known))
      for (const element of gone) springs.delete(element)
      return gone
    },
  }
}

/** What floated and went: it runs back to where it came from, and fades. */
function createGhost(canvas: HTMLCanvasElement) {
  let going: { floating: FloatingPane; spring: SpringRect; age: number } | null = null
  return {
    start: (floating: FloatingPane) => {
      going = { floating, spring: springAt(floating.pane.rect), age: 0 }
    },
    draw(brush: PlateBrush, scene: GlassScene, seconds: number): boolean {
      if (!going) return false
      going.age += seconds
      const { floating, spring, age } = going
      canvas.hidden = age >= ghostSeconds
      if (canvas.hidden) going = null
      else {
        stepSpring(spring, floating.origin, seconds)
        const pane = { ...floating.pane, rect: spring.now }
        drawGhost(brush, scene, pane, canvas, 1 - age / ghostSeconds)
      }
      return going !== null
    },
  }
}

/** Remembers what floats, to know how it looked when it is gone. */
function createFloating(ghost: ReturnType<typeof createGhost>) {
  const known = new Map<HTMLElement, FloatingPane>()
  return {
    keep(panes: readonly PaneElement[], mood: GlassMood): void {
      for (const pane of panes.filter(({ kind }) => kind === 'over')) {
        const origin = known.get(pane.element)?.origin ?? originOf(pane, mood.origin)
        known.set(pane.element, { pane, origin })
      }
    },
    release(gone: readonly HTMLElement[], isStill: boolean): void {
      for (const element of gone) {
        const floating = known.get(element)
        known.delete(element)
        if (floating && !isStill) ghost.start(floating)
      }
    },
  }
}

function drawGround(painter: GlassPainter, scene: GlassScene, panes: GlassPane[], ratio: number) {
  const { width, height } = scene
  painter.paint(scene, panes, { x: 0, y: 0, width, height, ratio, isOver: false, hasShadow: true })
}

/**
 * Draws the glass of the window. Null when the graphics card cannot.
 *
 * @example const stage = createGlassStage({ ground, ghost }, createWebglGlassPainter)
 */
export function createGlassStage(
  { ground, ghost }: StageCanvases,
  createPainter: CreateGlassPainter,
): GlassStage | null {
  const canvas = document.createElement('canvas')
  const under = createPainter(ground)
  const over = under && createPainter(canvas)
  if (!under || !over) return null
  const swing = createSwing()
  const leaving = createGhost(ghost)
  const floating = createFloating(leaving)
  return {
    draw(mood, seconds) {
      const shown = shownPanes(document)
      const scene = sceneOf(mood)
      const brush = { canvas, painter: over, ratio: mood.ratio }
      floating.release(swing.drop(shown), mood.isStill)
      const { panes, isMoving } = swing.follow(shown, mood, seconds)
      floating.keep(panes, mood)
      drawGround(
        under,
        scene,
        panes.filter(({ kind }) => kind !== 'over'),
        mood.ratio,
      )
      for (const pane of panes)
        if (pane.kind === 'over') dressElement(brush, scene, pane, pane.element)
      return leaving.draw(brush, scene, seconds) || isMoving
    },
    dispose: () => {
      // The drawing can end while a pane is on its way out, which would stay over the window.
      ghost.hidden = true
      under.dispose()
      over.dispose()
    },
  }
}
