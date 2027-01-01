import { FitAddon } from '@xterm/addon-fit'
import { WebglAddon } from '@xterm/addon-webgl'
import { type ITerminalOptions, Terminal } from '@xterm/xterm'
import type { CommandMark } from '../../types/terminal/commandMark'
import type { CursorShape } from '../../types/terminal/terminalPreferences'
import { defaultFont } from '../fonts/fontStorage'
import { fontStackOf } from '../fonts/paintFont'
import { xtermColorsOf } from '../themes/themeTones'
import { type DrawnCommandBlocks, drawCommandBlocks } from './blocks/drawCommandBlocks'
import { writeMarked } from './blocks/writeMarked'
import { drawTypedAhead } from './echo/drawTypedAhead'
import { defaultFontSize } from './fontSizeStorage'
import { resumeTerminal } from './resume/resumeTerminal'
import { type DrawnSuggestion, drawSuggestion } from './suggestions/drawSuggestion'
import { usesSuggestionKey } from './suggestions/suggestionKeys'
import type { TerminalScreen, TerminalSurroundings } from './terminalScreen'
import { type ReadShortcut, type TerminalShortcut, terminalShortcutOf } from './terminalShortcuts'
import '@xterm/xterm/css/xterm.css'

const scrollbackLines = 10_000

const terminalOptions: ITerminalOptions = {
  scrollback: scrollbackLines,
  fontFamily: fontStackOf(defaultFont.family),
  fontSize: defaultFontSize,
  cursorBlink: true,
  // What is drawn behind the text shows through: see blocks/commandBlocks.css.
  allowTransparency: true,
  // For the decorations between two sessions: see resume/resumeTerminal.ts.
  allowProposedApi: true,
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

/** xterm.js asks one handler alone, so this takes all keys that are not for the shell. */
function takeKeys(
  terminal: Terminal,
  suggestion: DrawnSuggestion | undefined,
  actionOf: ReadShortcut,
  listener: (shortcut: TerminalShortcut) => void,
): void {
  terminal.attachCustomKeyEventHandler((event) => {
    // Without a suggestion its keys are those of the shell.
    if (suggestion && usesSuggestionKey(event, suggestion, actionOf)) {
      event.preventDefault()
      return false
    }
    const shortcut = terminalShortcutOf(actionOf(event))
    if (!shortcut) return true
    if (event.type === 'keydown') {
      // Otherwise the webview would also paste, or zoom the page.
      event.preventDefault()
      listener(shortcut)
    }
    return false
  })
}

/**
 * Dragging changes the selection many times. It is finished when the button of the mouse
 * goes up, which can be anywhere in the window.
 */
function followSelection(terminal: Terminal) {
  let isChanged = false
  let listener: (text: string) => void = () => {}
  const listening = terminal.onSelectionChange(() => {
    isChanged = true
  })
  function onMouseUp(): void {
    const text = isChanged ? terminal.getSelection() : ''
    isChanged = false
    if (text) listener(text)
  }
  window.addEventListener('mouseup', onMouseUp)
  return {
    onSelected: (next: typeof listener) => {
      listener = next
    },
    dispose: () => {
      listening.dispose()
      window.removeEventListener('mouseup', onMouseUp)
    },
  }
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

const cursorStyles = {
  block: 'block',
  line: 'bar',
  underline: 'underline',
} as const satisfies Record<CursorShape, ITerminalOptions['cursorStyle']>

type Appearance = Pick<
  TerminalScreen,
  | 'setFontSize'
  | 'setFontFamily'
  | 'setCursor'
  | 'setTheme'
  | 'size'
  | 'setInputOn'
  | 'focus'
  | 'dispose'
>

function controlsOf(
  terminal: Terminal,
  container: HTMLElement,
  fitting: ReturnType<typeof fitToContainer>,
  layers: readonly Pick<DrawnCommandBlocks, 'dispose'>[],
): Appearance {
  return {
    setFontSize: (pixels) => {
      terminal.options.fontSize = pixels
      fitting.refit()
    },
    setFontFamily: (family) => {
      terminal.options.fontFamily = fontStackOf(family)
      // Another font can have a wider letter.
      fitting.refit()
    },
    setCursor: (shape, isBlinking) => {
      terminal.options.cursorStyle = cursorStyles[shape]
      terminal.options.cursorBlink = isBlinking
      // For the cursor behind what was typed ahead: see echo/typedAhead.css.
      container.dataset.cursor = shape
    },
    setTheme: (theme) => {
      terminal.options.theme = xtermColorsOf(theme)
    },
    size: () => ({ columns: terminal.cols, rows: terminal.rows }),
    setInputOn: (isOn) => {
      terminal.options.disableStdin = !isOn
    },
    focus: () => terminal.focus(),
    dispose: () => {
      fitting.stop()
      for (const layer of layers) layer.dispose()
      terminal.dispose()
    },
  }
}

/**
 * Draws an xterm.js terminal inside `container`, the blocks of commands around it and what
 * was typed before a server far away echoes it, with the rest of an earlier command.
 *
 * @example const screen = openXtermScreen(containerElement, { texts, onCopyOutput })
 */
export function openXtermScreen(
  container: HTMLElement,
  surroundings: TerminalSurroundings,
): TerminalScreen {
  const terminal = new Terminal(terminalOptions)
  terminal.open(container)
  useWebglRenderer(terminal)
  const blocks = drawCommandBlocks(terminal, container, surroundings)
  const typedAhead = drawTypedAhead(terminal, container)
  const { commands } = surroundings
  // After typedAhead, which has to hear of each key first.
  const suggestion = commands && drawSuggestion(terminal, container, { commands, typedAhead })
  const selecting = followSelection(terminal)
  const layers = [blocks, typedAhead, selecting, ...(suggestion ? [suggestion] : [])]
  const fitting = fitToContainer(terminal, container)
  const onMark = (mark: CommandMark) => {
    blocks.note(mark)
    typedAhead.note(mark)
    suggestion?.note(mark)
  }
  const startOver: TerminalScreen['startOver'] = (describe) => {
    const running = blocks.isRunning() ? { command: suggestion?.running() ?? '' } : null
    return resumeTerminal(terminal, describe(running), () => {
      for (const layer of [blocks, typedAhead, suggestion]) layer?.noteLoss()
    })
  }
  return {
    startOver,
    ...listenToTerminal(terminal),
    ...controlsOf(terminal, container, fitting, layers),
    write: (chunk, onParsed, marks = []) =>
      writeMarked(terminal, chunk, marks, {
        onMark,
        onParsed: () => {
          typedAhead.receive()
          suggestion?.receive()
          onParsed()
        },
      }),
    onShortcut: (actionOf, listener) => takeKeys(terminal, suggestion, actionOf, listener),
    onSelected: selecting.onSelected,
    selection: () => terminal.getSelection(),
    paste: (text) => terminal.paste(text),
  }
}
