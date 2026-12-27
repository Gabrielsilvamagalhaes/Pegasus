import type { FontSizeStorage } from '../fontSizeStorage'

/** Keeps the saved size in `saved`. */
export class FakeFontSizeStorage implements FontSizeStorage {
  saved: number | null = null

  load(): number | null {
    return this.saved
  }

  save(pixels: number): void {
    this.saved = pixels
  }
}
