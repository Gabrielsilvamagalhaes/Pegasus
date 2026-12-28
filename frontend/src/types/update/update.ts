import type { CallFailure } from '../../services/callFailure'

/** What the updater can be doing. After `installed` comes the restart. */
export const updatePhases = ['idle', 'checking', 'downloading', 'installing', 'installed'] as const

/** One of `updatePhases`. */
export type UpdatePhase = (typeof updatePhases)[number]

/** What there is to show about updates of Pegasus. */
export interface UpdateState {
  /** The running version, empty in a development build. */
  current: string
  /** Whether a release can replace this build. */
  updatable: boolean
  phase: UpdatePhase
  /** The newer version, empty when none is known. */
  available: string
  sizeBytes: number
  receivedBytes: number
  /** Whether GitHub answered since Pegasus started. */
  checked: boolean
  /** Why the last step that the user asked for failed. */
  failure: CallFailure | null
  /** Whether Pegasus looks for updates by itself. */
  automatic: boolean
  /** How many sessions a restart ends. */
  activeSessions: number
  /** Installs the version in a terminal, empty where Pegasus can do that itself. */
  manualCommand: string
}
