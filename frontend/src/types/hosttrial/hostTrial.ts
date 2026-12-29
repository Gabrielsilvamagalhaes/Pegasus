import type { HostDetails, HostId } from '../hosts/host'
import type { HostAuthentication } from '../keyauth/authentication'

/**
 * A host as its form has it. `password` is what was typed, empty for the saved one:
 * pass it on and never keep it.
 */
export interface HostCandidate extends Pick<HostDetails, 'address' | 'port' | 'user'> {
  /** Null for a host that was not saved yet. */
  id: HostId | null
  authentication: HostAuthentication
  password: string
}

/** What the sections of the form say about how to log in. */
export type HostLogin = Pick<HostCandidate, 'authentication' | 'password'>
