import type { ChatWidthStorage } from '../chatWidthStorage'

/** Keeps the saved width in `saved`. */
export class FakeChatWidthStorage implements ChatWidthStorage {
  saved: number | null = null

  load(): number | null {
    return this.saved
  }

  save(pixels: number): void {
    this.saved = pixels
  }
}
