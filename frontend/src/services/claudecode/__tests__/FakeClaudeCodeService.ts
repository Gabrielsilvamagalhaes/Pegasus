import type {
  ClaudeCodeRegistration,
  RegistrationState,
} from '../../../types/claudecode/claudeCode'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ClaudeCodeService } from '../claudeCodeService'

/**
 * Keeps the registration in memory. Set `commandError` to make register and
 * unregister reject, `readError` for the registration.
 */
export class FakeClaudeCodeService implements ClaudeCodeService {
  commandError: Error | null = null
  readError: Error | null = null
  /** Makes replace remove the entry and then reject. */
  lostEntryError: Error | null = null
  state: ClaudeCodeRegistration
  readonly calls: string[] = []
  readonly listeners = new Set<(connected: boolean) => void>()

  constructor(state: Partial<ClaudeCodeRegistration> = {}) {
    this.state = {
      cliFound: true,
      state: 'not_registered',
      foundCommand: '',
      foundScope: '',
      queryCommand: '',
      output: '',
      problem: '',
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
    this.change('register', 'registered')
  }

  async unregister(): Promise<void> {
    this.change('unregister', 'not_registered')
  }

  async replace(seen: string): Promise<void> {
    if (this.lostEntryError) {
      this.change(`replace ${seen}`, 'not_registered')
      throw this.lostEntryError
    }
    this.change(`replace ${seen}`, 'registered')
  }

  watchAgentConnection(listener: (connected: boolean) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  connect(connected: boolean): void {
    for (const listener of this.listeners) listener(connected)
  }

  private change(call: string, state: RegistrationState): void {
    this.calls.push(call)
    if (this.commandError) throw this.commandError
    this.state.state = state
  }
}
