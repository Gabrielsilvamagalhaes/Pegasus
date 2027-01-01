import type { InjectionKey } from 'vue'
import type { FontFamily } from '../../types/fonts/font'
import type { CommandMark } from '../../types/terminal/commandMark'
import type { TerminalSize } from '../../types/terminal/terminal'
import type { CursorShape } from '../../types/terminal/terminalPreferences'
import type { Theme } from '../../types/themes/theme'
import type { BlockSurroundings } from './blocks/drawCommandBlocks'
import type { DescribeLoss } from './resume/resumeTerminal'
import type { UsedCommands } from './suggestions/drawSuggestion'
import type { ReadShortcut, TerminalShortcut } from './terminalShortcuts'

/** A terminal emulator drawn inside an element, which it always fills. */
export interface TerminalScreen {
  /**
   * `onParsed` runs once the emulator has consumed the chunk. The marks in it, in order,
   * become the blocks of commands around the text.
   */
  write(chunk: Uint8Array, onParsed: () => void, marks?: readonly CommandMark[]): void
  onInput(listener: (typed: Uint8Array) => void): void
  onResize(listener: (size: TerminalSize) => void): void
  /**
   * Keys the application takes for itself instead of sending them to the shell.
   * `actionOf` is asked at each press, so what the user changes counts at once.
   */
  onShortcut(actionOf: ReadShortcut, listener: (shortcut: TerminalShortcut) => void): void
  /** Told the text once the user finished selecting it. */
  onSelected(listener: (text: string) => void): void
  /** The selected text, empty without a selection. */
  selection(): string
  /** Enters text as the user pasting it, which reaches the `onInput` listener. */
  paste(text: string): void
  setFontSize(pixels: number): void
  /** The letters have to be loaded: see loadTerminalFont.ts. */
  setFontFamily(family: FontFamily): void
  setCursor(shape: CursorShape, isBlinking: boolean): void
  setTheme(theme: Theme): void
  size(): TerminalSize
  /** While the input is off, keys and pasted text go nowhere. */
  setInputOn(isOn: boolean): void
  /**
   * Gets ready for another session under what the lost one drew, and says what happened in
   * between. Resolves once the screen can take the output of that session.
   */
  startOver(describe: DescribeLoss): Promise<void>
  focus(): void
  dispose(): void
}

/** What is drawn around the text of a terminal, and from what. */
export interface TerminalSurroundings extends BlockSurroundings {
  /** The commands to suggest. Without them the terminal suggests nothing. */
  commands?: UsedCommands
}

/** Draws a new terminal inside `container`, with what `surroundings` has for it. */
export type OpenTerminalScreen = (
  container: HTMLElement,
  surroundings: TerminalSurroundings,
) => TerminalScreen

/**
 * Injects the function that draws terminals.
 *
 * @example const openScreen = injectRequired(terminalScreenKey)
 */
export const terminalScreenKey: InjectionKey<OpenTerminalScreen> = Symbol('OpenTerminalScreen')
