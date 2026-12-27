/** What Claude Code has under the name "pegasus". State in internal/claudecode. */
export const registrationStates = [
  'not_registered',
  'registered',
  'other_command',
  'other_scope',
  'unknown',
] as const

export type RegistrationState = (typeof registrationStates)[number]

/** What is known about Pegasus in Claude Code. Registration in internal/claudecode. */
export interface ClaudeCodeRegistration {
  cliFound: boolean
  state: RegistrationState
  /** What the registered server runs, in `other_command`. */
  foundCommand: string
  /** Where the server is, in `other_scope`. */
  foundScope: string
  /** These three explain `unknown`. */
  queryCommand: string
  output: string
  problem: string
  /** Empty when the relay was not found in `relaySearched`. */
  relayPath: string
  relaySearched: string
  /** Registers the relay from a terminal. Empty when the relay was not found. */
  manualCommand: string
}

/** A command the user can run to get out of a failed replacement. */
export interface ClaudeCodeRecovery {
  intro: string
  command: string
  /** Whether it stays until the user dismisses it. */
  dismissible: boolean
}
