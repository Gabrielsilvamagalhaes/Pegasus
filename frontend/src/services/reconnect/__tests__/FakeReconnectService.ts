import { reactive } from 'vue'
import type { HostId } from '../../../types/hosts/host'
import type { PasswordLogin, TerminalSessionId } from '../../../types/terminal/terminal'
import type { LostTerminal, ReconnectService } from '../reconnectService'

/** One call that opens or checks something. */
export interface ReconnectCall {
  way: 'saved' | 'secret' | 'ask' | 'typed' | 'check'
  target: HostId | string
  lost?: LostTerminal
}

/**
 * A test adds to `unanswered` the sessions whose server went silent. Each call fails with
 * the next of `failures`, or else with `error`. Without one it opens `new-1`, `new-2` and
 * so on. `hold` keeps the calls waiting until `release`.
 */
export class FakeReconnectService implements ReconnectService {
  readonly unanswered = reactive(new Set<TerminalSessionId>())
  readonly calls: ReconnectCall[] = []
  readonly secrets: string[] = []
  failures: Error[] = []
  error: Error | null = null
  private opened = 0
  private gate: Promise<void> = Promise.resolve()
  release: () => void = () => {}

  wasUnanswered(id: TerminalSessionId): boolean {
    return this.unanswered.has(id)
  }

  hold(): void {
    this.gate = new Promise((resolve) => {
      this.release = resolve
    })
  }

  reconnectHost(id: HostId, lost: LostTerminal, secret?: string): Promise<TerminalSessionId> {
    if (secret !== undefined) this.secrets.push(secret)
    return this.open({ way: secret === undefined ? 'saved' : 'secret', target: id, lost })
  }

  askAndReconnectHost(id: HostId, lost: LostTerminal): Promise<TerminalSessionId> {
    return this.open({ way: 'ask', target: id, lost })
  }

  reconnectTyped(login: PasswordLogin, lost: LostTerminal): Promise<TerminalSessionId> {
    this.secrets.push(login.password)
    return this.open({ way: 'typed', target: login.address, lost })
  }

  async checkServer({ address }: { address: string }): Promise<void> {
    await this.answer({ way: 'check', target: address })
  }

  private async open(call: ReconnectCall): Promise<TerminalSessionId> {
    await this.answer(call)
    return `new-${++this.opened}`
  }

  private async answer(call: ReconnectCall): Promise<void> {
    this.calls.push(call)
    const failure = this.failures.shift() ?? this.error
    await this.gate
    if (failure) throw failure
  }
}
