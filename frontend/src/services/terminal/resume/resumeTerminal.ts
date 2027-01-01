import type { Terminal } from '@xterm/xterm'
import './resumeTerminal.css'

/** What ran when a session was lost. The command is empty when nobody knows it. */
export interface RunningCommand {
  command: string
}

/** Says what happened, one text for each line. */
export type DescribeLoss = (running: RunningCommand | null) => readonly string[]

/** Ends a sequence that the lost session left half sent. */
const cancelSequence = '\x18'
/** Goes back from the screen of a program, with the cursor where that started. */
const leaveAlternateScreen = '\x1b[?1049l'
/**
 * What a program switched on and never off again: mouse reports, focus reports, bracketed
 * paste, held output, keys of applications, insert mode, colors, margins, no cursor.
 */
const resetModes =
  '\x1b[?9l\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1005l\x1b[?1006l\x1b[?1015l\x1b[?1004l' +
  '\x1b[?2004l\x1b[?2026l\x1b[?1l\x1b[?7h\x1b[?25h\x1b>\x1b[4l\x1b[!p\x1b[0m'

// biome-ignore lint/suspicious/noControlCharactersInRegex: these are what must not get through
const controlCharacters = /[\x00-\x1f\x7f-\x9f]/g

/** Writes as bytes, so that a character that was cut in two ends here. */
function write(terminal: Terminal, text: string): Promise<void> {
  return new Promise((resolve) => terminal.write(new TextEncoder().encode(text), resolve))
}

/** How far below the cursor the last line with text is. */
function linesBelowCursor({ buffer: { active }, rows }: Terminal): number {
  for (let row = rows - 1; row > active.cursorY; row--) {
    if (active.getLine(active.baseY + row)?.translateToString(true)) return row - active.cursorY
  }
  return 0
}

/** Goes to the first empty line under all that the lost session drew. */
function toFreeLine(terminal: Terminal): string {
  const { active } = terminal.buffer
  const below = linesBelowCursor(terminal)
  const text = active.getLine(active.baseY + active.cursorY)?.translateToString(true)
  if (!below && !text && active.cursorX === 0) return ''
  return `${below ? `\x1b[${below}B` : ''}\r\n`
}

/** Draws a line over the whole width at the top of the line of the cursor. */
function drawRule(terminal: Terminal): void {
  const marker = terminal.registerMarker(0)
  terminal
    .registerDecoration({ marker, width: terminal.cols })
    ?.onRender((element) => element.classList.add('session-rule'))
}

/** The server chose some of the text, such as the name of a command. */
function plainText(text: string): string {
  return text.replace(controlCharacters, ' ')
}

/** Breaks between words: a terminal by itself cuts them, and one in a split is narrow. */
function wrapWords(text: string, columns: number): string {
  const lines = ['']
  for (const word of text.split(' ')) {
    const line = lines.at(-1) ?? ''
    const longer = line ? `${line} ${word}` : word
    if (!line || longer.length <= columns) lines[lines.length - 1] = longer
    else lines.push(word)
  }
  return lines.join('\r\n')
}

// Not in faint text: xterm.js draws that on a box of its own over Liquid Glass.
async function writeNote(terminal: Terminal, lines: readonly string[]): Promise<void> {
  drawRule(terminal)
  for (const line of lines) {
    await write(terminal, `${wrapWords(plainText(line), terminal.cols)}\r\n`)
  }
  drawRule(terminal)
}

/**
 * Makes a terminal ready for another session, under what the lost one drew: nothing that
 * one left switched on is left. `onEnd` runs when the cursor is on a free line, before
 * `lines` are written there.
 *
 * @example await resumeTerminal(terminal, ['Connection lost'], () => blocks.end())
 */
export async function resumeTerminal(
  terminal: Terminal,
  lines: readonly string[],
  onEnd: () => void,
): Promise<void> {
  await write(terminal, cancelSequence)
  if (terminal.buffer.active.type === 'alternate') await write(terminal, leaveAlternateScreen)
  await write(terminal, resetModes)
  await write(terminal, toFreeLine(terminal))
  onEnd()
  await writeNote(terminal, lines)
}
