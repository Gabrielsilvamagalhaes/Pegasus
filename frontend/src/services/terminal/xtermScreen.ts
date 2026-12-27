import { FitAddon } from '@xterm/addon-fit'
import { WebglAddon } from '@xterm/addon-webgl'
import { type ITerminalOptions, Terminal } from '@xterm/xterm'
import type { TerminalScreen } from './terminalScreen'
import '@xterm/xterm/css/xterm.css'

const scrollbackLines = 10_000

const terminalOptions: ITerminalOptions = {
  scrollback: scrollbackLines,
  fontFamily: '"JetBrains Mono", "DejaVu Sans Mono", monospace',
  fontSize: 14,
  cursorBlink: true,
  theme: { background: '#101418', foreground: '#dbe2e8', cursor: '#4fb3a5' },
}

/** Falls back to the DOM renderer when WebGL is missing or its context is lost. */
function useWebglRenderer(terminal: Terminal): void {
  const webgl = new WebglAddon()
  webgl.onContextLoss(() => webgl.dispose())
  try {
    terminal.loadAddon(webgl)
  } catch (error) {
    console.info(JSON.stringify({ event: 'webgl_renderer_unavailable', reason: String(error) }))
  }
}

function fitToContainer(terminal: Terminal, container: HTMLElement): () => void {
  const fit = new FitAddon()
  terminal.loadAddon(fit)
  const observer = new ResizeObserver(() => fit.fit())
  observer.observe(container)
  return () => observer.disconnect()
}

function bytesOfBinaryString(binary: string): Uint8Array {
  return Uint8Array.from(binary, (character) => character.charCodeAt(0))
}

/**
 * Draws an xterm.js terminal inside `container`.
 *
 * @example const screen = openXtermScreen(containerElement)
 */
export function openXtermScreen(container: HTMLElement): TerminalScreen {
  const terminal = new Terminal(terminalOptions)
  const encoder = new TextEncoder()
  terminal.open(container)
  useWebglRenderer(terminal)
  const stopFitting = fitToContainer(terminal, container)
  return {
    write: (chunk, onParsed) => terminal.write(chunk, onParsed),
    onInput: (listener) => {
      terminal.onData((text) => listener(encoder.encode(text)))
      // Old-style mouse reports are not valid UTF-8, so xterm.js sends them apart.
      terminal.onBinary((binary) => listener(bytesOfBinaryString(binary)))
    },
    onResize: (listener) => {
      terminal.onResize(({ cols, rows }) => listener({ columns: cols, rows }))
    },
    focus: () => terminal.focus(),
    dispose: () => {
      stopFitting()
      terminal.dispose()
    },
  }
}
