import type { Terminal } from '@xterm/xterm'

/** Writes `text` and waits until the terminal parsed it. */
export function writeText(terminal: Terminal, text: string): Promise<void> {
  return new Promise((resolve) => terminal.write(text, resolve))
}
