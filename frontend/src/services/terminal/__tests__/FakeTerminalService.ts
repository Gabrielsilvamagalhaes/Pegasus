import type {
  PasswordLogin,
  TerminalEndReason,
  TerminalSessionId,
  TerminalSize,
} from '../../../types/terminal/terminal'
import type { TerminalService, Unsubscribe } from '../terminalService'

/** Records calls and lets a test play the backend with `print` and `end`. */
export class FakeTerminalService implements TerminalService {
  readonly sessionId: TerminalSessionId = 'fake-session'
  readonly logins: PasswordLogin[] = []
  readonly typed: string[] = []
  readonly sizes: TerminalSize[] = []
  readonly credits: number[] = []
  readonly closed: TerminalSessionId[] = []
  /** When set, `openWithPassword` rejects with it. */
  openError: Error | null = null
  private outputListeners = new Set<(chunk: Uint8Array) => void>()
  private endListeners = new Set<(reason: TerminalEndReason) => void>()

  async openWithPassword(login: PasswordLogin): Promise<TerminalSessionId> {
    this.logins.push(login)
    if (this.openError) throw this.openError
    return this.sessionId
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
    this.end('closed')
  }

  onOutput(_: TerminalSessionId, listener: (chunk: Uint8Array) => void): Unsubscribe {
    this.outputListeners.add(listener)
    return () => this.outputListeners.delete(listener)
  }

  onEnded(_: TerminalSessionId, listener: (reason: TerminalEndReason) => void): Unsubscribe {
    this.endListeners.add(listener)
    return () => this.endListeners.delete(listener)
  }

  print(text: string): void {
    const chunk = new TextEncoder().encode(text)
    for (const listener of this.outputListeners) listener(chunk)
  }

  end(reason: TerminalEndReason): void {
    for (const listener of [...this.endListeners]) listener(reason)
  }
}
