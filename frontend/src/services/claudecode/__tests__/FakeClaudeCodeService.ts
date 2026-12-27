import type { ClaudeCodeRegistration } from '../../../types/claudecode/claudeCode'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ClaudeCodeService } from '../claudeCodeService'

/**
 * Keeps the registration in memory. Set `commandError` to make register and
 * unregister reject, `readError` for the registration.
 */
export class FakeClaudeCodeService implements ClaudeCodeService {
  commandError: Error | null = null
  readError: Error | null = null
  state: ClaudeCodeRegistration
  readonly calls: ('register' | 'unregister')[] = []
  readonly listeners = new Set<(connected: boolean) => void>()

  constructor(state: Partial<ClaudeCodeRegistration> = {}) {
    this.state = {
      cliFound: true,
      registered: false,
      relayPath: '/usr/bin/pegasus-mcp',
      relaySearched: '/usr/bin/pegasus-mcp, PATH',
      manualCommand: 'claude mcp add --scope user pegasus -- /usr/bin/pegasus-mcp',
      ...state,
    }
  }

  async registration(): Promise<ClaudeCodeRegistration> {
    if (this.readError) throw this.readError
    return { ...this.state }
  }

  async register(): Promise<void> {
    this.change('register', true)
  }

  async unregister(): Promise<void> {
    this.change('unregister', false)
  }

  watchAgentConnection(listener: (connected: boolean) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  connect(connected: boolean): void {
    for (const listener of this.listeners) listener(connected)
  }

  private change(call: 'register' | 'unregister', registered: boolean): void {
    this.calls.push(call)
    if (this.commandError) throw this.commandError
    this.state.registered = registered
  }
}
