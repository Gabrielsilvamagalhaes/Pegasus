import type { GlassPane, GlassRect, GlassScene } from '../../types/glass/glassPane'
import type { GlassPainter } from './glassPainter'

/** Where the shadow has faded, unless the element cuts it off before. */
const shadowRoom = 60

/** The pane is painted on `canvas`, and copied to where it shows. */
export interface PlateBrush {
  canvas: HTMLCanvasElement
  painter: GlassPainter
  ratio: number
}

/**
 * Draws one pane on a canvas of its own size, which is over the text of others. Its shadow
 * needs `room` around it, and is not drawn without.
 *
 * @example drawPlate(brush, scene, pane, plate, 0)
 */
export function drawPlate(
  { canvas, painter, ratio }: PlateBrush,
  scene: GlassScene,
  pane: GlassPane,
  plate: HTMLCanvasElement,
  room: number,
): GlassRect {
  const { x, y, width, height } = pane.rect
  const outer = {
    x: x - room,
    y: y - room,
    width: Math.max(1, width + 2 * room),
    height: Math.max(1, height + 2 * room),
  }
  // Cut off at the edge of the element, a shadow would only be dark corners around the pane.
  painter.paint(scene, [pane], { ...outer, ratio, isOver: true, hasShadow: room > 0 })
  plate.width = canvas.width
  plate.height = canvas.height
  plate.getContext('2d')?.drawImage(canvas, 0, 0)
  return outer
}

function moveTo(plate: HTMLElement, rect: GlassRect, left: number, top: number): void {
  Object.assign(plate.style, {
    left: `${rect.x - left}px`,
    top: `${rect.y - top}px`,
    width: `${rect.width}px`,
    height: `${rect.height}px`,
  })
}

/**
 * Whether what leaves the element is cut off, as what scrolls in a dialog is.
 *
 * @example if (cutsOff(dialog)) growInPlace()
 */
export function cutsOff(element: HTMLElement): boolean {
  return ['auto', 'scroll', 'hidden', 'clip'].includes(getComputedStyle(element).overflowY)
}

/** The blur of CSS shows only where the pane has grown to. */
function clipFrost(frost: HTMLElement, box: DOMRect, { x, y, width, height }: GlassRect): void {
  const sides = [y - box.y, box.right - x - width, box.bottom - y - height, x - box.x]
  frost.style.clipPath = `inset(${sides.map((side) => `${side}px`).join(' ')} round 22px)`
}

/**
 * Draws the pane under an element that floats, where GlassPlate.vue is in it.
 *
 * @example dressElement(brush, scene, pane, menu)
 */
export function dressElement(
  brush: PlateBrush,
  scene: GlassScene,
  pane: GlassPane,
  element: HTMLElement,
): void {
  const plate = element.querySelector<HTMLCanvasElement>(':scope > .glass-plate')
  const frost = element.querySelector<HTMLElement>(':scope > .glass-frost')
  if (!plate || !frost) return
  const outer = drawPlate(brush, scene, pane, plate, cutsOff(element) ? 0 : shadowRoom)
  const box = element.getBoundingClientRect()
  // An element is placed from inside the border of the one it is in, and scrolls with it.
  moveTo(plate, outer, box.x + element.clientLeft, box.y + element.clientTop - element.scrollTop)
  clipFrost(frost, box, pane.rect)
}

/**
 * Draws a pane that is on its way out on the canvas `ghost`, which covers no element.
 *
 * @example drawGhost(brush, scene, pane, ghost, 0.5)
 */
export function drawGhost(
  brush: PlateBrush,
  scene: GlassScene,
  pane: GlassPane,
  ghost: HTMLCanvasElement,
  opacity: number,
): void {
  moveTo(ghost, drawPlate(brush, scene, pane, ghost, shadowRoom), 0, 0)
  ghost.style.opacity = String(opacity)
}
