import { FitAddon } from '@xterm/addon-fit'
import { WebglAddon } from '@xterm/addon-webgl'
import { type ITerminalOptions, Terminal } from '@xterm/xterm'
import { defaultFontSize } from './fontSizeStorage'
import type { TerminalScreen } from './terminalScreen'
import { type TerminalShortcut, terminalShortcutOf } from './terminalShortcuts'
import '@xterm/xterm/css/xterm.css'

const scrollbackLines = 10_000

const terminalOptions: ITerminalOptions = {
  scrollback: scrollbackLines,
  fontFamily: '"JetBrains Mono", "DejaVu Sans Mono", monospace',
  fontSize: defaultFontSize,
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

function fitToContainer(terminal: Terminal, container: HTMLElement) {
  const fit = new FitAddon()
  terminal.loadAddon(fit)
  /** A container without a size would shrink the remote PTY to almost nothing. */
  const refit = () => {
    if (container.clientWidth && container.clientHeight) fit.fit()
  }
  const observer = new ResizeObserver(refit)
  observer.observe(container)
  return { refit, stop: () => observer.disconnect() }
}

function bytesOfBinaryString(binary: string): Uint8Array {
  return Uint8Array.from(binary, (character) => character.charCodeAt(0))
}

function takeShortcuts(terminal: Terminal, listener: (shortcut: TerminalShortcut) => void): void {
  terminal.attachCustomKeyEventHandler((event) => {
    const shortcut = terminalShortcutOf(event)
    if (!shortcut) return true
    if (event.type === 'keydown') {
      // Otherwise the webview would also paste, or zoom the page.
      event.preventDefault()
      listener(shortcut)
    }
    return false
  })
}

function listenToTerminal(terminal: Terminal): Pick<TerminalScreen, 'onInput' | 'onResize'> {
  const encoder = new TextEncoder()
  return {
    onInput: (listener) => {
      terminal.onData((text) => listener(encoder.encode(text)))
      // Old-style mouse reports are not valid UTF-8, so xterm.js sends them apart.
      terminal.onBinary((binary) => listener(bytesOfBinaryString(binary)))
    },
    onResize: (listener) => {
      terminal.onResize(({ cols, rows }) => listener({ columns: cols, rows }))
    },
  }
}

type Appearance = Pick<TerminalScreen, 'setFontSize' | 'focus' | 'dispose'>

function controlsOf(terminal: Terminal, fitting: ReturnType<typeof fitToContainer>): Appearance {
  return {
    setFontSize: (pixels) => {
      terminal.options.fontSize = pixels
      fitting.refit()
    },
    focus: () => terminal.focus(),
    dispose: () => {
      fitting.stop()
      terminal.dispose()
    },
  }
}

/**
 * Draws an xterm.js terminal inside `container`.
 *
 * @example const screen = openXtermScreen(containerElement)
 */
export function openXtermScreen(container: HTMLElement): TerminalScreen {
  const terminal = new Terminal(terminalOptions)
  terminal.open(container)
  useWebglRenderer(terminal)
  const fitting = fitToContainer(terminal, container)
  return {
    ...listenToTerminal(terminal),
    ...controlsOf(terminal, fitting),
    write: (chunk, onParsed) => terminal.write(chunk, onParsed),
    onShortcut: (listener) => takeShortcuts(terminal, listener),
    selection: () => terminal.getSelection(),
    paste: (text) => terminal.paste(text),
  }
}
