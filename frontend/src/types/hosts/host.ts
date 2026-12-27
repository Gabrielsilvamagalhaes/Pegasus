/** Identifies a saved host. The backend creates it. */
export type HostId = string

/** A free label used to find hosts. */
export type HostTag = string

/** What the user says about a host. It never holds a secret. */
export interface HostDetails {
  name: string
  address: string
  port: number
  user: string
  tags: HostTag[]
}

/** A saved host. */
export interface Host extends HostDetails {
  id: HostId
}
