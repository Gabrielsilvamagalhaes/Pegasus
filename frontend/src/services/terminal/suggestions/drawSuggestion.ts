import type { Terminal } from '@xterm/xterm'
import type { CommandMark } from '../../../types/terminal/commandMark'
import { cellOf, createCursorLayer } from '../echo/cursorLayer'
import type { DrawnTypedAhead } from '../echo/drawTypedAhead'
import { EnteredLine } from './enteredLine'
import { suggestedRest } from './suggestedRest'
import './suggestion.css'

/** The commands of the server that a terminal is on. */
export interface UsedCommands {
  /** Those that the user added, then those that ran, each with the latest first. */
  bestFirst(): readonly string[]
  /** Told of every line that the user ran and the shell had a command for. */
  onRun(command: string): void
}

/** The rest of an earlier command, drawn behind what the user types. */
export interface DrawnSuggestion {
  /** Takes in a mark, when the terminal got exactly to it. */
  note(mark: CommandMark): void
  /** Is for when the terminal took in more output. */
  receive(): void
  /** Types the rest for the user, without running it. False when none is shown. */
  accept(): boolean
  /** Sends a Tab to the shell for it to complete the line. False when none is shown. */
  completeInShell(): boolean
  /** The command that runs now, or an empty text. */
  running(): string
  /** The session was lost. */
  noteLoss(): void
  dispose(): void
}

/** Cuts what does not fit in the row, which the last cell tells. */
function restCells(rest: string, room: number): HTMLElement[] {
  if (room < 2) return []
  const shown = rest.length > room ? `${rest.slice(0, room - 1)}…` : rest
  return [...shown].map((char) => cellOf(char, 'suggested-char'))
}

/**
 * Shows the rest of the first command that starts with what is typed at a prompt.
 * `typedAhead` has to hear of a key first. What it does not know is not completed.
 *
 * @example const suggestion = drawSuggestion(terminal, container, { commands, typedAhead })
 */
export function drawSuggestion(
  terminal: Terminal,
  container: HTMLElement,
  { commands, typedAhead }: { commands: UsedCommands; typedAhead: DrawnTypedAhead },
): DrawnSuggestion {
  const layer = createCursorLayer(terminal, container, 'suggestion')
  const line = new EnteredLine(terminal, commands.onRun)
  const current = () => {
    const [shown, pending] = [line.shown(), typedAhead.pending()]
    if (shown === null || pending === null) return { rest: '', column: 0 }
    return {
      rest: suggestedRest(commands.bestFirst(), shown + pending),
      column: pending.length,
    }
  }
  const redraw = () => {
    const { rest, column } = current()
    layer.show(restCells(rest, layer.room() - column), column)
  }
  const listening = [
    terminal.onData((text) => {
      line.type(text, performance.now())
      redraw()
    }),
    terminal.onScroll(redraw),
    terminal.onResize(redraw),
  ]
  return {
    note: (mark) => {
      line.note(mark, performance.now())
      redraw()
    },
    receive: redraw,
    running: () => line.running,
    noteLoss: () => {
      line.noteLoss()
      redraw()
    },
    accept: () => {
      const { rest } = current()
      if (rest) terminal.input(rest)
      return rest !== ''
    },
    completeInShell: () => {
      const isShown = current().rest !== ''
      if (isShown) terminal.input('\t')
      return isShown
    },
    dispose: () => {
      for (const part of [...listening, line, layer]) part.dispose()
    },
  }
}
