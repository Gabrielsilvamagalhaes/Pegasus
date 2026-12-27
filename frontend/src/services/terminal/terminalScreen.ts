import type { InjectionKey } from 'vue'
import type { TerminalSize } from '../../types/terminal/terminal'
import type { TerminalShortcut } from './terminalShortcuts'

/** A terminal emulator drawn inside an element, which it always fills. */
export interface TerminalScreen {
  /** `onParsed` runs once the emulator has consumed the chunk. */
  write(chunk: Uint8Array, onParsed: () => void): void
  onInput(listener: (typed: Uint8Array) => void): void
  onResize(listener: (size: TerminalSize) => void): void
  /** Keys the application takes for itself instead of sending them to the shell. */
  onShortcut(listener: (shortcut: TerminalShortcut) => void): void
  /** The selected text, empty without a selection. */
  selection(): string
  /** Enters text as the user pasting it, which reaches the `onInput` listener. */
  paste(text: string): void
  setFontSize(pixels: number): void
  focus(): void
  dispose(): void
}

/** Draws a new terminal inside `container`. */
export type OpenTerminalScreen = (container: HTMLElement) => TerminalScreen

/**
 * Injects the function that draws terminals.
 *
 * @example const openScreen = injectRequired(terminalScreenKey)
 */
export const terminalScreenKey: InjectionKey<OpenTerminalScreen> = Symbol('OpenTerminalScreen')
