import type { CallFailure } from '../../services/callFailure'

/** What the updater can be doing. After `installed` comes the restart. */
export const updatePhases = ['idle', 'checking', 'downloading', 'installing', 'installed'] as const

/** One of `updatePhases`. */
export type UpdatePhase = (typeof updatePhases)[number]

/** What a change can be for the user, in the order they are shown. */
export const changeKinds = ['new', 'improved', 'fixed'] as const

/** One of `changeKinds`. */
export type ChangeKind = (typeof changeKinds)[number]

/** One thing that is different for the user. */
export interface VersionChange {
  kind: ChangeKind
  title: string
  text: string
}

/** What one version brought. Its texts can come from GitHub: they are never markup. */
export interface VersionNews {
  version: string
  /** The day, as 2027-01-02. */
  published: string
  changes: VersionChange[]
}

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
  /**
   * What the offered version and those skipped on the way to it bring, or else what the
   * running one and those before it brought. The newest is first.
   */
  news: VersionNews[]
  /** Whether this version runs for the first time, in place of an older one. */
  updated: boolean
  /** That older version, empty when it is not known. */
  previous: string
}
