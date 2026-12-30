import type { FontFamily } from '../../../types/fonts/font'
import type { CommandMark } from '../../../types/terminal/commandMark'
import type { TerminalSize } from '../../../types/terminal/terminal'
import type { Theme } from '../../../types/themes/theme'
import type { TerminalScreen } from '../terminalScreen'
import type { ReadShortcut, TerminalShortcut } from '../terminalShortcuts'

/**
 * Records what is drawn and lets a test play the user with `type`, `resizeTo`,
 * `press`, `select` and by setting `selected`.
 */
export class FakeTerminalScreen implements TerminalScreen {
  drawn = ''
  readonly marks: CommandMark[] = []
  selected = ''
  fontSize = 0
  fontFamily = ''
  cursor = ''
  theme = ''
  focused = false
  disposed = false
  private inputListener: (typed: Uint8Array) => void = () => {}
  private resizeListener: (size: TerminalSize) => void = () => {}
  private selectedListener: (text: string) => void = () => {}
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

  onShortcut(_: ReadShortcut, listener: (shortcut: TerminalShortcut) => void): void {
    this.shortcutListener = listener
  }

  onSelected(listener: (text: string) => void): void {
    this.selectedListener = listener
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

  setFontFamily(family: FontFamily): void {
    this.fontFamily = family
  }

  setCursor(shape: string, isBlinking: boolean): void {
    this.cursor = isBlinking ? `${shape}, blinking` : shape
  }

  setTheme({ id }: Theme): void {
    this.theme = id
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

  select(text: string): void {
    this.selected = text
    this.selectedListener(text)
  }

  press(shortcut: TerminalShortcut): void {
    this.shortcutListener(shortcut)
  }
}
