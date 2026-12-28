import type { CommandMark } from '../../../types/terminal/commandMark'
import type {
  LiveSession,
  PasswordLogin,
  TerminalEndReason,
  TerminalSessionId,
  TerminalSize,
} from '../../../types/terminal/terminal'
import type { OutputListener, TerminalService, Unsubscribe } from '../terminalService'

/**
 * Records calls and lets a test play the backend with `print`, `end` and
 * `announce`. The first session is `sessionId`, the next ones add a number.
 */
export class FakeTerminalService implements TerminalService {
  readonly sessionId: TerminalSessionId = 'fake-session'
  readonly logins: PasswordLogin[] = []
  readonly typed: string[] = []
  readonly sizes: TerminalSize[] = []
  readonly credits: number[] = []
  readonly closed: TerminalSessionId[] = []
  /** What `listSessions` returns. */
  live: LiveSession[] = []
  /** When set, `openWithPassword` rejects with it. */
  openError: Error | null = null
  private opened = 0
  private openedListeners = new Set<(session: LiveSession) => void>()
  private outputListeners = new Map<TerminalSessionId, Set<OutputListener>>()
  private endListeners = new Map<TerminalSessionId, Set<(reason: TerminalEndReason) => void>>()

  async openWithPassword(login: PasswordLogin): Promise<TerminalSessionId> {
    this.logins.push(login)
    if (this.openError) throw this.openError
    return this.nextSessionId()
  }

  protected nextSessionId(): TerminalSessionId {
    this.opened++
    return this.opened === 1 ? this.sessionId : `${this.sessionId}-${this.opened}`
  }

  async listSessions(): Promise<LiveSession[]> {
    return this.live
  }

  onOpened(listener: (session: LiveSession) => void): Unsubscribe {
    this.openedListeners.add(listener)
    return () => this.openedListeners.delete(listener)
  }

  announce(session: LiveSession): void {
    for (const listener of this.openedListeners) listener(session)
  }

  async write(_: TerminalSessionId, typed: Uint8Array): Promise<void> {
    this.typed.push(new TextDecoder().decode(typed))
  }

  async resize(_: TerminalSessionId, size: TerminalSize): Promise<void> {
    this.sizes.push(size)
  }

  async grantOutputCredit(_: TerminalSessionId, bytes: number): Promise<void> {
    this.credits.push(bytes)
  }

  async close(id: TerminalSessionId): Promise<void> {
    this.closed.push(id)
    this.end('closed', id)
  }

  onOutput(id: TerminalSessionId, listener: OutputListener): Unsubscribe {
    const listeners = this.outputListeners.get(id) ?? new Set()
    this.outputListeners.set(id, listeners.add(listener))
    return () => listeners.delete(listener)
  }

  onEnded(id: TerminalSessionId, listener: (reason: TerminalEndReason) => void): Unsubscribe {
    const listeners = this.endListeners.get(id) ?? new Set()
    this.endListeners.set(id, listeners.add(listener))
    return () => listeners.delete(listener)
  }

  print(
    text: string,
    id: TerminalSessionId = this.sessionId,
    marks: readonly CommandMark[] = [],
  ): void {
    const chunk = new TextEncoder().encode(text)
    for (const listener of this.outputListeners.get(id) ?? []) listener(chunk, marks)
  }

  end(reason: TerminalEndReason, id: TerminalSessionId = this.sessionId): void {
    for (const listener of [...(this.endListeners.get(id) ?? [])]) listener(reason)
  }
}
