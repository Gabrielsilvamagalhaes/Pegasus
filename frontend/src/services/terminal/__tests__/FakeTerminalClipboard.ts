import type { TerminalClipboard } from '../terminalClipboard'

/** A clipboard holding `text`. Set `error` to make writes reject. */
export class FakeTerminalClipboard implements TerminalClipboard {
  text = ''
  error: Error | null = null

  async read(): Promise<string> {
    return this.text
  }

  async write(text: string): Promise<void> {
    if (this.error) throw this.error
    this.text = text
  }
}
