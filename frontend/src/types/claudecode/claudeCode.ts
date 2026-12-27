/** What is known about Pegasus in Claude Code. Registration in internal/claudecode. */
export interface ClaudeCodeRegistration {
  cliFound: boolean
  registered: boolean
  /** Empty when the relay was not found in `relaySearched`. */
  relayPath: string
  relaySearched: string
  /** Registers the relay from a terminal. Empty when the relay was not found. */
  manualCommand: string
}
