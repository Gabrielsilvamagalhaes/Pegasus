import type { TerminalSize } from '../../../types/terminal/terminal'
import type { TerminalScreen } from '../terminalScreen'

/** Records what is drawn and lets a test play the user with `type` and `resizeTo`. */
export class FakeTerminalScreen implements TerminalScreen {
  drawn = ''
  focused = false
  disposed = false
  private inputListener: (typed: Uint8Array) => void = () => {}
  private resizeListener: (size: TerminalSize) => void = () => {}

  write(chunk: Uint8Array, onParsed: () => void): void {
    this.drawn += new TextDecoder().decode(chunk)
    onParsed()
  }

  onInput(listener: (typed: Uint8Array) => void): void {
    this.inputListener = listener
  }

  onResize(listener: (size: TerminalSize) => void): void {
    this.resizeListener = listener
  }

  focus(): void {
    this.focused = true
  }

  dispose(): void {
    this.disposed = true
  }

  type(text: string): void {
    this.inputListener(new TextEncoder().encode(text))
  }

  resizeTo(size: TerminalSize): void {
    this.resizeListener(size)
  }
}
