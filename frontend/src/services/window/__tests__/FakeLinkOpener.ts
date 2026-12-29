import type { LinkOpener } from '../linkOpener'

/** Remembers what was opened. */
export class FakeLinkOpener implements LinkOpener {
  readonly opened: string[] = []

  async open(address: string): Promise<void> {
    this.opened.push(address)
  }
}
