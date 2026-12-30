import type { GlassLook } from '../../../types/glass/glassLook'
import { defaultGlassLook, type GlassLookStorage } from '../glassLookStorage'

/** Keeps the look in `saved`. */
export class FakeGlassLookStorage implements GlassLookStorage {
  saved: GlassLook = defaultGlassLook

  load(): GlassLook {
    return this.saved
  }

  save(look: GlassLook): void {
    this.saved = look
  }
}
