import type { TerminalClipboard } from '../terminalClipboard'

/** A clipboard holding `text`. */
export class FakeTerminalClipboard implements TerminalClipboard {
  text = ''

  async read(): Promise<string> {
    return this.text
  }

  async write(text: string): Promise<void> {
    this.text = text
  }
}
