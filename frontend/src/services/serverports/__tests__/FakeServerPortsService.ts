import type { OpenPort, PortScheme, ServerPort } from '../../../types/serverports/serverPort'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ServerPortsService } from '../serverPortsService'

/** An error of the backend, such as "no_answer". */
export function serverPortsError(kind: string, port = 0): Error {
  const params = { port: String(port) }
  return new Error(kind, { cause: { code: `serverports.${kind}`, detail: kind, params } })
}

/**
 * One server in memory. A port speaks HTTP unless `schemes` says else, and has the same
 * number here unless `localPorts` does. Set `error` to make reading and opening reject.
 * `hold` keeps ports from opening until its result is called.
 */
export class FakeServerPortsService implements ServerPortsService {
  error: Error | null = null
  readonly schemes: Record<number, PortScheme> = {}
  readonly localPorts: Record<number, number> = {}
  /** The ports that were asked to open, with the session. */
  readonly asked: [TerminalSessionId, ServerPort][] = []
  nowOpen: OpenPort[] = []
  private readonly listeners = new Set<() => void>()
  private held: Promise<void> = Promise.resolve()

  constructor(public found: ServerPort[] = []) {}

  /** How many listeners are subscribed. */
  get listeningTo(): number {
    return this.listeners.size
  }

  hold(): () => void {
    let release = () => {}
    this.held = new Promise((resolve) => {
      release = resolve
    })
    return () => release()
  }

  async listening(): Promise<ServerPort[]> {
    if (this.error) throw this.error
    return this.found
  }

  async opened(): Promise<OpenPort[]> {
    return this.nowOpen
  }

  async open(id: TerminalSessionId, port: ServerPort): Promise<OpenPort> {
    this.asked.push([id, port])
    await this.held
    if (this.error) throw this.error
    const known = this.nowOpen.find((open) => open.port === port.port)
    if (known) return known
    const opened = {
      ...port,
      id: `open-${port.port}`,
      localPort: this.localPorts[port.port] ?? port.port,
      scheme: this.schemes[port.port] ?? 'http',
    }
    this.change([...this.nowOpen, opened])
    return opened
  }

  async close(id: string): Promise<void> {
    this.change(this.nowOpen.filter((open) => open.id !== id))
  }

  onChanged(listener: () => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** Plays the backend: these ports are open now. */
  change(open: OpenPort[]): void {
    this.nowOpen = open
    for (const listener of [...this.listeners]) listener()
  }
}
