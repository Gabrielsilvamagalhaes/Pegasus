import type { CommandMark } from '../../../types/terminal/commandMark'
import type { TerminalSize } from '../../../types/terminal/terminal'
import type { TerminalScreen } from '../terminalScreen'
import type { TerminalShortcut } from '../terminalShortcuts'

/**
 * Records what is drawn and lets a test play the user with `type`, `resizeTo`,
 * `press` and by setting `selected`.
 */
export class FakeTerminalScreen implements TerminalScreen {
  drawn = ''
  readonly marks: CommandMark[] = []
  selected = ''
  fontSize = 0
  focused = false
  disposed = false
  private inputListener: (typed: Uint8Array) => void = () => {}
  private resizeListener: (size: TerminalSize) => void = () => {}
  private shortcutListener: (shortcut: TerminalShortcut) => void = () => {}

  write(chunk: Uint8Array, onParsed: () => void, marks: readonly CommandMark[] = []): void {
    this.drawn += new TextDecoder().decode(chunk)
    this.marks.push(...marks)
    onParsed()
  }

  onInput(listener: (typed: Uint8Array) => void): void {
    this.inputListener = listener
  }

  onResize(listener: (size: TerminalSize) => void): void {
    this.resizeListener = listener
  }

  onShortcut(listener: (shortcut: TerminalShortcut) => void): void {
    this.shortcutListener = listener
  }

  selection(): string {
    return this.selected
  }

  paste(text: string): void {
    this.type(text)
  }

  setFontSize(pixels: number): void {
    this.fontSize = pixels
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

  press(shortcut: TerminalShortcut): void {
    this.shortcutListener(shortcut)
  }
}
