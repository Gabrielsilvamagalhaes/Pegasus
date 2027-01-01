import type {
  SystemdChange,
  SystemdOutcome,
  SystemdOverview,
  SystemdUnit,
} from '../../../types/systemd/systemd'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { SystemdService } from '../systemdService'

/** A service that runs for two hours, overridable field by field. */
export function systemdUnit(name: string, over: Partial<SystemdUnit> = {}): SystemdUnit {
  return {
    unit: `${name}.service`,
    description: `The ${name} service`,
    state: 'running',
    secondsAgo: 7200,
    memoryBytes: 0,
    process: name,
    tries: 0,
    result: 'success',
    exitStatus: 0,
    startup: 'yes',
    file: `/usr/lib/systemd/system/${name}.service`,
    origin: 'package',
    risk: '',
    canReload: false,
    lastLines: [],
    ...over,
  }
}

/** An error of the backend, such as "needs_password". */
export function systemdError(kind: string, params: Record<string, string> = {}): Error {
  return new Error(kind, { cause: { code: `systemd.${kind}`, detail: kind, params } })
}

/**
 * The services of a server in memory. Set `error` to make every read reject with it, and
 * `changeError` for the changes and the logs. With a `password`, sudo wants that one. `hold`
 * keeps a change from settling until its result is called.
 */
export class FakeSystemdService implements SystemdService {
  services: SystemdUnit[] = []
  mayAct = true
  password = ''
  error: Error | null = null
  changeError: Error | null = null
  outcome: SystemdOutcome = { aftermath: { hasFailed: false, seconds: 0 }, keepFailure: '' }
  readonly asked: TerminalSessionId[] = []
  readonly changes: SystemdChange[] = []
  readonly followed: string[] = []
  private held: Promise<void> = Promise.resolve()

  hold(): () => void {
    let release = () => {}
    this.held = new Promise((resolve) => {
      release = resolve
    })
    return () => release()
  }

  async overview(id: TerminalSessionId): Promise<SystemdOverview> {
    this.asked.push(id)
    if (this.error) throw this.error
    return { version: '255', mayAct: this.mayAct, services: this.services }
  }

  async change(_: TerminalSessionId, change: SystemdChange): Promise<SystemdOutcome> {
    this.changes.push(change)
    await this.held
    if (this.changeError) throw this.changeError
    if (this.password && change.password !== this.password) {
      throw systemdError(change.password ? 'wrong_password' : 'needs_password')
    }
    const state = change.action === 'stop' ? 'stopped' : 'running'
    this.services = this.services.map((item) =>
      item.unit === change.unit ? { ...item, state, secondsAgo: 5 } : item,
    )
    return this.outcome
  }

  async followLogs(_: TerminalSessionId, unit: string): Promise<TerminalSessionId> {
    if (this.changeError) throw this.changeError
    this.followed.push(unit)
    return `logs-of-${unit}`
  }
}
