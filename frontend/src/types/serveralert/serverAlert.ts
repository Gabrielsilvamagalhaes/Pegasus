import type { TerminalTarget } from '../terminal/terminal'

/** What can have a limit. The one of storage counts for each disk. */
export type AlertMetric = 'cpu' | 'memory' | 'storage'

/** Above `percent` there is an alert, unless it is off. */
export interface AlertLimit {
  isOn: boolean
  percent: number
}

/** The limits of a server. */
export type AlertLimits = Record<AlertMetric, AlertLimit>

/** The limits that count for one server. */
export interface ServerLimits extends AlertLimits {
  /** The server does not follow the limits of every server. */
  isOwn: boolean
}

/** Something of a connected server that is above its limit now. */
export interface ServerAlert {
  server: TerminalTarget
  name: string
  metric: AlertMetric
  /** The place of the disk, for storage only. The server wrote it. */
  mountedOn: string
  percent: number
  limit: number
  /** In bytes, for storage only. */
  free: number
  /** Milliseconds since 1970. */
  since: number
}
