import { createCoalescedSender } from '../../services/terminal/coalescedSender'
import type { OpenTerminalScreen, TerminalScreen } from '../../services/terminal/terminalScreen'
import type { TerminalService } from '../../services/terminal/terminalService'
import type { TerminalSessionId, TerminalSize } from '../../types/terminal/terminal'

/**
 * How much output may be on its way to the screen. Larger windows raise
 * throughput; smaller ones make Ctrl+C take effect sooner.
 */
export const outputWindowBytes = 256 * 1024

/** Connects a session to a terminal on screen. */
export interface TerminalStream {
  /** Draws the session inside `container` until the returned function runs. */
  attach(container: HTMLElement, id: TerminalSessionId): () => void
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

/**
 * Carries input, size and paced output between sessions and screens.
 *
 * @example const detach = useTerminalStream(service, openScreen).attach(element, id)
 */
export function useTerminalStream(
  service: TerminalService,
  openScreen: OpenTerminalScreen,
): TerminalStream {
  function attach(container: HTMLElement, id: TerminalSessionId): () => void {
    const screen = openScreen(container)
    const grantCredit = createCoalescedSender<number>({
      merge: (pending, next) => pending + next,
      send: (bytes) => service.grantOutputCredit(id, bytes),
      onFailure: logCallFailure,
    })
    sendUserActions(screen, service, id)
    const stopOutput = service.onOutput(id, (chunk) => {
      screen.write(chunk, () => grantCredit(chunk.length))
    })
    grantCredit(outputWindowBytes)
    screen.focus()
    return () => {
      stopOutput()
      screen.dispose()
    }
  }

  return { attach }
}
