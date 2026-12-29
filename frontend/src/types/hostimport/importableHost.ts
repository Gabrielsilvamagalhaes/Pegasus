import type { CallFailure } from '../../services/callFailure'
import type { HostDetails } from '../hosts/host'
import type { HostAuthentication } from '../keyauth/authentication'

/** A host to save, with how it authenticates. It holds no secret. */
export interface HostImport extends HostDetails {
  authentication: HostAuthentication
}

/** A host of the SSH config, and what stands in its way. Its name is its alias, which is unique. */
export interface ImportableHost extends HostImport {
  /** The name of a saved host with the same login, or empty. */
  savedAs: string
  /** What ssh reaches the host through, which Pegasus does not do, or empty. */
  proxy: string
  /** Why the host cannot be saved, or null. */
  problem: CallFailure | null
}

/** What the SSH config has to offer. */
export interface ImportableHosts {
  path: string
  hosts: ImportableHost[]
}
