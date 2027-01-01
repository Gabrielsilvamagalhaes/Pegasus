import type { HostId } from '../hosts/host'

/** When the user last connected to a host, in milliseconds since 1970. */
export interface LastConnection {
  hostId: HostId
  at: number
}
