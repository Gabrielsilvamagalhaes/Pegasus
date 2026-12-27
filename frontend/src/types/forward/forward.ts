import type { HostId } from '../hosts/host'

/** Identifies a saved forward. The backend creates it. */
export type ForwardId = string

/** What the user says about a forward. The remote host is resolved by the server. */
export interface ForwardDetails {
  label: string
  localPort: number
  remoteHost: string
  remotePort: number
}

/** A saved forward of one host. */
export interface Forward extends ForwardDetails {
  id: ForwardId
  hostId: HostId
}

/** What a forward is doing. */
export type ForwardState = 'stopped' | 'active' | 'failed'

/**
 * The state of one forward. `code` is `forward.<code>`; an active forward has
 * one when its last connection did not reach the remote service.
 */
export interface ForwardStatus {
  forwardId: ForwardId
  state: ForwardState
  code: string
  params: Record<string, string>
}
