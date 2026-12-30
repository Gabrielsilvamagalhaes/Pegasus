import type { ChosenFont } from '../../../types/fonts/font'
import { defaultFont, type FontStorage } from '../fontStorage'

/** Keeps the font in `saved`. */
export class FakeFontStorage implements FontStorage {
  saved: ChosenFont = defaultFont

  load(): ChosenFont {
    return this.saved
  }

  save(font: ChosenFont): void {
    this.saved = font
  }
}
