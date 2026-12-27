/** How much an agent may do on a host without asking: Level in Go. */
export type PolicyLevel = 'approve_all' | 'allowlist' | 'automatic'

/** One line of an allowlist: a command name, or a whole command. */
export type AllowlistEntry = string

/** What the user chooses for a host. */
export interface HostPolicy {
  level: PolicyLevel
  allowlist: AllowlistEntry[]
}

/** A policy as it is stored, with what the host makes possible. */
export interface SavedHostPolicy extends HostPolicy {
  /** False when the login user of the host is root, or could be root in disguise. */
  canBeAutomatic: boolean
}
