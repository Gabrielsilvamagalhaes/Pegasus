import { changeKinds, type UpdateState, type VersionNews } from '../../../types/update/update'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { UpdateService } from '../updateService'

/** Pegasus 0.1.0 as installed, with nothing newer known. */
export function updateState(changes: Partial<UpdateState> = {}): UpdateState {
  return {
    current: '0.1.0',
    updatable: true,
    phase: 'idle',
    available: '',
    sizeBytes: 0,
    receivedBytes: 0,
    checked: false,
    failure: null,
    automatic: true,
    activeSessions: 0,
    manualCommand: '',
    news: [],
    updated: false,
    previous: '',
    ...changes,
  }
}

/** A version that brought one change of each title, such as "fixed: Scroll bars". */
export function versionNews(version: string, ...changes: string[]): VersionNews {
  return {
    version,
    published: '2027-01-02',
    changes: changes.map((change) => {
      const [kind, title = ''] = change.split(': ')
      return {
        kind: changeKinds.find((known) => known === kind) ?? 'new',
        title,
        text: `${title}.`,
      }
    }),
  }
}

/** A backend in memory. `failures` rejects the call of that name. */
export class FakeUpdateService implements UpdateService {
  failures: Partial<Record<keyof UpdateService, Error>> = {}
  calls: string[] = []
  private listeners = new Set<() => void>()

  constructor(public current: UpdateState = updateState()) {}

  async state(): Promise<UpdateState> {
    if (this.failures.state) throw this.failures.state
    return this.current
  }

  onChanged(listener: () => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** Plays a change in the backend. */
  become(changes: Partial<UpdateState>): void {
    this.current = { ...this.current, ...changes }
    for (const listener of this.listeners) listener()
  }

  get listening(): number {
    return this.listeners.size
  }

  check = () => this.record('check')
  install = () => this.record('install')
  cancelDownload = () => this.record('cancelDownload')
  restart = (agreedSessions: number) => this.record('restart', agreedSessions)

  async setAutomatic(automatic: boolean): Promise<void> {
    await this.record('setAutomatic', automatic)
    this.current = { ...this.current, automatic }
  }

  private async record(call: keyof UpdateService, ...sent: (number | boolean)[]): Promise<void> {
    this.calls.push([call, ...sent].join(' '))
    const failure = this.failures[call]
    if (failure) throw failure
  }
}
