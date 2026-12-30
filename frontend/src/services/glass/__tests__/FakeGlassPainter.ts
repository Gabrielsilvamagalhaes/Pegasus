import type { GlassPane, GlassScene } from '../../../types/glass/glassPane'
import type { GlassFrame, GlassPainter } from '../glassPainter'

/** Remembers what it was asked to paint. */
export class FakeGlassPainter implements GlassPainter {
  painted: { scene: GlassScene; panes: readonly GlassPane[]; frame: GlassFrame }[] = []
  isDisposed = false

  paint(scene: GlassScene, panes: readonly GlassPane[], frame: GlassFrame): void {
    this.painted.push({ scene, panes, frame })
  }

  dispose(): void {
    this.isDisposed = true
  }
}

/** Gives a painter for each canvas, or none, as without a graphics card. */
export class FakeGlassPainters {
  made: FakeGlassPainter[] = []
  hasGraphicsCard = true

  create = (): FakeGlassPainter | null => {
    if (!this.hasGraphicsCard) return null
    const painter = new FakeGlassPainter()
    this.made.push(painter)
    return painter
  }
}
