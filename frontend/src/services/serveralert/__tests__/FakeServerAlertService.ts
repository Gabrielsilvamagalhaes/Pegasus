import type { AlertLimits, ServerAlert, ServerLimits } from '../../../types/serveralert/serverAlert'
import type { TerminalTarget } from '../../../types/terminal/terminal'
import type { Unsubscribe } from '../../terminal/terminalService'
import type { ServerAlertService } from '../serverAlertService'

/** A disk of db-1 of mountActivity.ts, overridable field by field. */
export function serverAlert(over: Partial<ServerAlert> = {}): ServerAlert {
  return {
    server: { user: 'root', address: '10.0.0.2', port: 22 },
    name: 'db-1',
    metric: 'storage',
    mountedOn: '/srv',
    percent: 93,
    limit: 90,
    free: 14 * 1024 ** 3,
    since: new Date().setHours(14, 12, 0, 0),
    ...over,
  }
}

/** Limits of 90 percent, overridable one by one. */
export function alertLimits(over: Partial<AlertLimits> = {}): AlertLimits {
  const usual = { isOn: true, percent: 90 }
  return { cpu: usual, memory: usual, storage: usual, ...over }
}

const keyOf = ({ user, address, port }: TerminalTarget) => `${user}@${address}:${port}`

/** Limits and alerts in memory. Set `error` to make every call reject with it. */
export class FakeServerAlertService implements ServerAlertService {
  error: Error | null = null
  shared = alertLimits()
  readonly own = new Map<string, AlertLimits>()
  hasNotices = true
  private readonly changed = new Set<() => void>()
  private readonly raised = new Set<(alerts: ServerAlert[]) => void>()

  constructor(private alerts: ServerAlert[] = []) {}

  /** Replaces the alerts, as a reading of the servers does. */
  become(alerts: ServerAlert[]): void {
    this.alerts = alerts
    this.tellChanged()
  }

  /** Tells the window of alerts that are new. */
  raise(alerts: ServerAlert[]): void {
    this.become(alerts)
    for (const listener of this.raised) listener(alerts)
  }

  private tellChanged(): void {
    for (const listener of this.changed) listener()
  }

  private async save(apply: () => void): Promise<void> {
    if (this.error) throw this.error
    apply()
    this.tellChanged()
  }

  async list(): Promise<ServerAlert[]> {
    if (this.error) throw this.error
    return this.alerts
  }

  async limitsOf(server: TerminalTarget): Promise<ServerLimits> {
    const own = this.own.get(keyOf(server))
    return { ...(own ?? this.shared), isOwn: !!own }
  }

  saveShared(limits: AlertLimits): Promise<void> {
    return this.save(() => {
      this.shared = limits
    })
  }

  saveOwn(server: TerminalTarget, limits: AlertLimits): Promise<void> {
    return this.save(() => this.own.set(keyOf(server), limits))
  }

  useShared(server: TerminalTarget): Promise<void> {
    return this.save(() => this.own.delete(keyOf(server)))
  }

  async readNotices(): Promise<boolean> {
    return this.hasNotices
  }

  async saveNotices(isEnabled: boolean): Promise<void> {
    if (this.error) throw this.error
    this.hasNotices = isEnabled
  }

  onChanged(listener: () => void): Unsubscribe {
    this.changed.add(listener)
    return () => this.changed.delete(listener)
  }

  onRaised(listener: (alerts: ServerAlert[]) => void): Unsubscribe {
    this.raised.add(listener)
    return () => this.raised.delete(listener)
  }
}
