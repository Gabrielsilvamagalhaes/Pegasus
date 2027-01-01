import type { IMarker, Terminal } from '@xterm/xterm'
import type { CommandMark } from '../../../types/terminal/commandMark'
import { isTerminalReply } from '../echo/typedAhead'

/** Where the user started to type, and what the prompt before it looked like. */
interface LineStart {
  marker: IMarker
  column: number
  prompt: string
}

/** What a shell answers for a command it does not have, as a password typed by mistake. */
const commandNotFound = 127

/**
 * Milliseconds before a prompt in which a key may still be on its way to the shell. The
 * shell then shows it as part of the line, which starts before the next key.
 */
const keyTravelTime = 1000

/**
 * Reads the line that the user types at a prompt from the text of the terminal, so that it
 * has what the shell completed and nothing that was typed out of sight. Only the marks of
 * the shell integration say where a prompt is and that a line ran. When it cannot be sure
 * where the line starts, it knows none.
 *
 * @example const line = new EnteredLine(terminal, (command) => remember(command))
 */
export class EnteredLine {
  private start: LineStart | null = null
  private promptPlace: { marker: IMarker; column: number } | null = null
  /** Whether what is typed goes to the prompt, wherever the line in it starts. */
  private isAtPrompt = false
  private isStartKnown = false
  private isEntered = false
  private lastKeyAway = Number.NEGATIVE_INFINITY
  /** Whether the user typed since the last prompt, to a program or ahead of the shell. */
  private hasTypedAway = false
  private ran = ''

  constructor(
    private readonly terminal: Terminal,
    private readonly onRun: (command: string) => void,
  ) {}

  note(mark: CommandMark, now: number): void {
    if (mark.kind === 'line_started') this.ran = this.textUntilCursorLine()
    if (mark.kind === 'prompt') this.report(mark.exitCode)
    this.forget()
    if (mark.kind !== 'prompt') return
    this.isAtPrompt = true
    // The shell cannot tell at its first prompt, where nobody typed yet.
    const isDrawnWithInput = mark.mayHaveInput && this.hasTypedAway
    this.isStartKnown = !isDrawnWithInput && now - this.lastKeyAway > keyTravelTime
    this.hasTypedAway = false
    const marker = this.terminal.registerMarker(0)
    this.promptPlace = { marker, column: this.terminal.buffer.active.cursorX }
  }

  /** Is for before the shell got `text`. */
  type(text: string, now: number): void {
    if (isTerminalReply(text)) return
    if (!this.isAtPrompt || this.isEntered) {
      this.lastKeyAway = now
      this.hasTypedAway = true
    } else if (this.isStartKnown && !this.start) this.begin()
    if (text.includes('\r')) this.isEntered = true
  }

  /** The line as far as the shell showed it, or null when the cursor is not at its end. */
  shown(): string | null {
    const { active } = this.terminal.buffer
    if (!this.start || this.isEntered || this.textAfterCursor()) return null
    const last = this.rowText(this.cursorRow, 0, active.cursorX)
    const isOneRow = this.start.marker.line === this.cursorRow
    if (isOneRow) return this.rowText(this.cursorRow, this.start.column, active.cursorX)
    const above = this.rowsFromStart(this.cursorRow)
    return above === null || !active.getLine(this.cursorRow)?.isWrapped ? null : above + last
  }

  /** The command that runs now, or an empty text. */
  get running(): string {
    return this.ran
  }

  /** The session was lost: nobody will tell how the line ended. */
  noteLoss(): void {
    this.ran = ''
    this.forget()
  }

  dispose(): void {
    this.forget()
  }

  private get cursorRow(): number {
    const { baseY, cursorY } = this.terminal.buffer.active
    return baseY + cursorY
  }

  private begin(): void {
    const { cursorX, type } = this.terminal.buffer.active
    const { promptPlace } = this
    // The prompt is not drawn yet, or has more on its right side.
    const isDrawn = promptPlace?.marker.line !== this.cursorRow || promptPlace.column !== cursorX
    this.isStartKnown = type === 'normal' && isDrawn && !this.textAfterCursor()
    if (!this.isStartKnown) return
    const marker = this.terminal.registerMarker(0)
    this.start = { marker, column: cursorX, prompt: this.rowText(this.cursorRow, 0, cursorX) }
  }

  /** The shell went to the next row before it says that the line runs. */
  private textUntilCursorLine(): string {
    return this.rowsFromStart(this.cursorRow)?.trimEnd() ?? ''
  }

  /** The rows from the start up to `end`, or null when they are not one line of the user. */
  private rowsFromStart(end: number): string | null {
    const { start } = this
    const { active } = this.terminal.buffer
    if (!start || active.type !== 'normal' || start.marker.line < 0) return null
    const first = start.marker.line
    if (end <= first || this.rowText(first, 0, start.column) !== start.prompt) return null
    let text = this.rowText(first, start.column)
    for (let row = first + 1; row < end; row++) {
      if (!active.getLine(row)?.isWrapped) return null
      text += this.rowText(row, 0)
    }
    return text
  }

  private textAfterCursor(): string {
    // A shell may write a space over what it deletes.
    return this.rowText(this.cursorRow, this.terminal.buffer.active.cursorX).trimEnd()
  }

  private rowText(row: number, from: number, to?: number): string {
    return this.terminal.buffer.active.getLine(row)?.translateToString(false, from, to) ?? ''
  }

  private report(exitCode: number | null): void {
    if (this.ran && exitCode !== commandNotFound) this.onRun(this.ran)
    this.ran = ''
  }

  private forget(): void {
    this.start?.marker.dispose()
    this.promptPlace?.marker.dispose()
    this.start = null
    this.promptPlace = null
    this.isAtPrompt = false
    this.isStartKnown = false
    this.isEntered = false
  }
}
