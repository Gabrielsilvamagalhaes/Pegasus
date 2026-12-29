import type { IDisposable, Terminal } from '@xterm/xterm'
import { startOfLine } from './blockOutput'
import { cursorNow } from './bufferPlaces'
import { looksLikePrompt } from './promptText'
import type { TrackedBlocks } from './trackedBlocks'

/** Milliseconds without output after which the cursor counts as waiting for the user. */
export const quietTime = 200

/** A prompt as it is on screen, and how many cells it takes. */
interface SeenPrompt {
  text: string
  cells: number
}

/**
 * Finds the prompts of a shell that a command started, as `sudo -i`, `su` or a shell in a
 * container. That one has no integration and sends no marks: a prompt is where the cursor
 * waits behind text that looks like one.
 *
 * @example const nestedPrompts = new NestedPrompts(terminal, blocks)
 */
export class NestedPrompts {
  private quiet: ReturnType<typeof setTimeout> | undefined
  private last: SeenPrompt | null = null
  private readonly listening: readonly IDisposable[]

  constructor(
    private readonly terminal: Terminal,
    private readonly blocks: TrackedBlocks,
  ) {
    this.listening = [
      terminal.onWriteParsed(() => this.waitForQuiet()),
      terminal.onData((text) => this.onInput(text)),
    ]
  }

  dispose(): void {
    clearTimeout(this.quiet)
    for (const each of this.listening) each.dispose()
  }

  private waitForQuiet(): void {
    clearTimeout(this.quiet)
    this.quiet = setTimeout(() => this.look(), quietTime)
  }

  /** Who types does not wait for the quiet, and their first key is not on screen yet. */
  private onInput(text: string): void {
    this.look()
    if (text.endsWith('\r')) this.blocks.noteNestedLine()
  }

  private look(): void {
    const { active } = this.terminal.buffer
    if (active.type === 'alternate' || !this.blocks.awaitsNestedPrompt) return
    const { place, column } = cursorNow(this.terminal)
    const start = this.promptStart(startOfLine(active, place.line, column), column)
    if (start !== null) this.blocks.noteNestedPrompt(start)
  }

  /** Where in the line the prompt starts. Output without a line end can be before it. */
  private promptStart(text: string, cells: number): number | null {
    const { last } = this
    if (last && text.endsWith(last.text)) return cells - last.cells
    // Something was typed at it already.
    if (last && text.startsWith(last.text)) return 0
    if (!looksLikePrompt(text)) return null
    this.last = { text, cells }
    return 0
  }
}
