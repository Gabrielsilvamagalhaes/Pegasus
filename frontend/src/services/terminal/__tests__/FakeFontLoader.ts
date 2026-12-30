import type { FontLoader } from '../loadTerminalFont'

/** Records the faces that were asked for. Set `outcome` to have the next ones fail or wait. */
export class FakeFontLoader implements FontLoader {
  readonly asked: string[] = []

  constructor(public outcome: Promise<FontFace[]> = Promise.resolve([])) {}

  load(font: string): Promise<FontFace[]> {
    this.asked.push(font)
    return this.outcome
  }
}
