import type { CommandMark } from '../../../types/terminal/commandMark'

/** The line that the user types in, as the terminal has it. */
export interface PromptLine {
  /** Remembers where the cursor is. */
  markCursor(): void
  /** The text from there to the cursor, or null when the cursor left that line. */
  textSinceMark(): string | null
  /** Whether nothing follows the cursor, so that what is typed goes to the end. */
  isCursorAtEnd(): boolean
}

/** Milliseconds until a key is echoed from which the user notices the wait. */
export const noticeableDelay = 25

/** How much the last echo counts in the delay, against all those before it. */
const newestWeight = 0.3

const printable = /^[\x20-\x7e]+$/
/** Backspace and Tab: the shell changes the line, and the user types on at its end. */
const lineChange = /^[\x7f\t]+$/
/** What the terminal answers by itself: reports of the cursor, of the focus and of what it is. */
// biome-ignore lint/suspicious/noControlCharactersInRegex: the replies start with Escape
const terminalReply = /^\x1b\[(?:[?>]?[\d;]*[cRny]|[IO])$/

/**
 * Whether the terminal itself sent `text`, and not the user.
 *
 * @example isTerminalReply('\x1b[I') // true: the terminal got the focus
 */
export function isTerminalReply(text: string): boolean {
  return terminalReply.test(text)
}

/**
 * Tells what the user typed at a prompt and the server did not echo yet, so that it can be
 * shown at once however far the server is. Only the marks of the shell integration say that
 * a prompt is there. From Enter to the next prompt it tells nothing, as a program may ask
 * for a password there. Neither does it after an echo that is not what was typed.
 *
 * @example typing.type('l', performance.now()); draw(typing.unechoed)
 */
export class TypedAhead {
  private isAtPrompt = false
  /** What was typed since the cursor was marked, and when each of it was. */
  private typed = ''
  private times: number[] = []
  private echoed = 0
  private pausedUntil = 0
  /** Until then a key may be on its way that nobody kept, because the line was changing. */
  private unsureUntil = 0
  private delay = 0

  constructor(private readonly line: PromptLine) {}

  /** Empty while the echo comes too fast to be missed. */
  get unechoed(): string {
    return this.delay < noticeableDelay ? '' : this.typed.slice(this.echoed)
  }

  /** All that has no echo yet, or null when that is not known. */
  pendingAt(now: number): string | null {
    return this.isAtPrompt && now >= this.unsureUntil ? this.typed.slice(this.echoed) : null
  }

  note(mark: CommandMark): void {
    this.forget()
    this.isAtPrompt = mark.kind === 'prompt'
  }

  /** The session is gone, and with it whatever had no echo. */
  noteLoss(): void {
    this.leavePrompt()
  }

  type(text: string, now: number): void {
    if (!this.isAtPrompt || isTerminalReply(text)) return
    if (lineChange.test(text)) this.pause(now)
    else if (!printable.test(text)) this.leavePrompt()
    else if (now >= this.pausedUntil) this.expect(text, now)
    else this.unsureUntil = now + 2 * this.delay
  }

  /** Is for when the terminal took in more output. */
  receive(now: number): void {
    if (!this.typed) return
    const echo = this.line.textSinceMark()
    if (echo === null || !this.typed.startsWith(echo)) {
      this.leavePrompt()
      return
    }
    if (echo.length > this.echoed) this.measure(now - (this.times[echo.length - 1] ?? now))
    this.echoed = echo.length
    if (this.echoed === this.typed.length) this.forget()
  }

  private expect(text: string, now: number): void {
    if (!this.typed) {
      if (!this.line.isCursorAtEnd()) {
        this.unsureUntil = now + 2 * this.delay
        return
      }
      this.line.markCursor()
    }
    this.typed += text
    for (const _ of text) this.times.push(now)
  }

  private measure(delay: number): void {
    this.delay = this.delay ? this.delay + (delay - this.delay) * newestWeight : delay
  }

  /** Until the shell showed the changed line, nobody knows where the next key goes. */
  private pause(now: number): void {
    this.forget()
    this.pausedUntil = now + 2 * this.delay
    this.unsureUntil = this.pausedUntil
  }

  private leavePrompt(): void {
    this.forget()
    this.isAtPrompt = false
  }

  private forget(): void {
    this.typed = ''
    this.times = []
    this.echoed = 0
  }
}
