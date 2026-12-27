import { createCoalescedSender } from '../../services/terminal/coalescedSender'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { OpenTerminalScreen, TerminalScreen } from '../../services/terminal/terminalScreen'
import type { TerminalService } from '../../services/terminal/terminalService'
import type { TerminalShortcut } from '../../services/terminal/terminalShortcuts'
import type { TerminalSessionId, TerminalSize } from '../../types/terminal/terminal'

/**
 * How much output may be on its way to the screen. Larger windows raise
 * throughput; smaller ones make Ctrl+C take effect sooner.
 */
export const outputWindowBytes = 256 * 1024

/** A shortcut that changes the font size of every terminal. */
export type FontShortcut = Exclude<TerminalShortcut, 'copy' | 'paste'>

/** A session drawn on screen. */
export interface AttachedTerminal {
  focus(): void
  setFontSize(pixels: number): void
  detach(): void
}

/** Connects a session to a terminal on screen. */
export interface TerminalStream {
  /** Draws the session inside `container` until `detach`. */
  attach(container: HTMLElement, id: TerminalSessionId): AttachedTerminal
}

/** What the terminal needs besides the session. */
export interface TerminalComforts {
  clipboard: TerminalClipboard
  onFontShortcut(shortcut: FontShortcut): void
}

function concatBytes(first: Uint8Array, second: Uint8Array): Uint8Array {
  const joined = new Uint8Array(first.length + second.length)
  joined.set(first)
  joined.set(second, first.length)
  return joined
}

/** Calls also fail when the session ends under them, which the UI shows by itself. */
function logCallFailure(error: unknown): void {
  console.info(JSON.stringify({ event: 'terminal_call_failed', reason: String(error) }))
}

function sendUserActions(
  screen: TerminalScreen,
  service: TerminalService,
  id: TerminalSessionId,
): void {
  screen.onInput(
    createCoalescedSender<Uint8Array>({
      merge: concatBytes,
      send: (typed) => service.write(id, typed),
      onFailure: logCallFailure,
    }),
  )
  screen.onResize(
    createCoalescedSender<TerminalSize>({
      merge: (_, latest) => latest,
      send: (size) => service.resize(id, size),
      onFailure: logCallFailure,
    }),
  )
}

function copySelection(screen: TerminalScreen, clipboard: TerminalClipboard): void {
  const selected = screen.selection()
  if (selected) clipboard.write(selected).catch(logCallFailure)
}

function handleShortcuts(screen: TerminalScreen, comforts: TerminalComforts): void {
  screen.onShortcut((shortcut) => {
    if (shortcut === 'copy') copySelection(screen, comforts.clipboard)
    else if (shortcut === 'paste') {
      comforts.clipboard
        .read()
        .then((text) => screen.paste(text))
        .catch(logCallFailure)
    } else comforts.onFontShortcut(shortcut)
  })
}

/** Draws the output as fast as the screen takes it, and no faster. */
function receiveOutput(
  screen: TerminalScreen,
  service: TerminalService,
  id: TerminalSessionId,
): () => void {
  const grantCredit = createCoalescedSender<number>({
    merge: (pending, next) => pending + next,
    send: (bytes) => service.grantOutputCredit(id, bytes),
    onFailure: logCallFailure,
  })
  const stopOutput = service.onOutput(id, (chunk) => {
    screen.write(chunk, () => grantCredit(chunk.length))
  })
  grantCredit(outputWindowBytes)
  return stopOutput
}

function attachedTerminal(screen: TerminalScreen, stopOutput: () => void): AttachedTerminal {
  return {
    focus: () => screen.focus(),
    setFontSize: (pixels) => screen.setFontSize(pixels),
    detach: () => {
      stopOutput()
      screen.dispose()
    },
  }
}

/**
 * Carries input, size, paced output and clipboard between sessions and screens.
 *
 * @example const terminal = useTerminalStream(service, openScreen, comforts).attach(element, id)
 */
export function useTerminalStream(
  service: TerminalService,
  openScreen: OpenTerminalScreen,
  comforts: TerminalComforts,
): TerminalStream {
  function attach(container: HTMLElement, id: TerminalSessionId): AttachedTerminal {
    const screen = openScreen(container)
    sendUserActions(screen, service, id)
    handleShortcuts(screen, comforts)
    return attachedTerminal(screen, receiveOutput(screen, service, id))
  }

  return { attach }
}
