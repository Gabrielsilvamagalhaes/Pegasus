/** What a service does now. `retrying` keeps failing and starts again by itself each time. */
export type ServiceState = 'running' | 'done' | 'stopped' | 'failed' | 'retrying' | 'working'

/** Who brought a service to the server. */
export type ServiceOrigin = 'created' | 'package' | 'system'

/** One service that systemd runs. */
export interface SystemdUnit {
  /** With its ending, such as "nginx.service". */
  unit: string
  description: string
  state: ServiceState
  /** How long it is in this state, -1 when nobody knows. */
  secondsAgo: number
  /** 0 when nobody counts it. */
  memoryBytes: number
  /** The name of its main process, empty for none. */
  process: string
  /** How often systemd started it again by itself. */
  tries: number
  /** How the last run ended, such as "exit-code", and the number it ended with. */
  result: string
  exitStatus: number
  startup: 'yes' | 'no' | 'needed'
  /** Empty for a service without a file. */
  file: string
  origin: ServiceOrigin
  /** What can go wrong when it ends, empty for nothing out of the ordinary. */
  risk: '' | 'ssh' | 'network' | 'system'
  canReload: boolean
  /** The end of its log. Only one that failed has it, where the user may read it. */
  lastLines: string[]
}

/** Every service of a server. Without `mayAct` the user can only look. */
export interface SystemdOverview {
  version: string
  mayAct: boolean
  services: SystemdUnit[]
}

/** What the user does to a service. */
export type ServiceAction = 'start' | 'stop' | 'restart' | 'reload'

/** One thing to do. `password` is the one of sudo, empty until the server wants it. */
export interface SystemdChange {
  action: ServiceAction
  unit: string
  password: string
  /** Saves the password with the host once sudo took it. */
  keepPassword: boolean
}

/** What became of a change that systemd made. */
export interface SystemdOutcome {
  /** Whether the service ended right after it started, and after how many seconds. */
  aftermath: { hasFailed: boolean; seconds: number }
  /** The code of why the password was not saved, empty when nothing went wrong. */
  keepFailure: string
}

/** The states that the filter tells apart. */
export const serviceFilters = ['failed', 'running', 'stopped'] as const
export type ServiceFilterState = (typeof serviceFilters)[number]

/** Which services to show: the ones with `text` in them and, unless it is null, in one state. */
export interface ServiceSearch {
  text: string
  state: ServiceFilterState | null
}
