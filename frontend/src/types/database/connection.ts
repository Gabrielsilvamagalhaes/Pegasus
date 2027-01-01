import type { HostId } from '../hosts/host'

/** Identifies a saved connection to a database. The backend creates it. */
export type ConnectionId = string

/** The way to a database: over the SSH connection of a saved host, or from this computer. */
export type DatabaseReach = 'server' | 'direct'

/** How a direct connection is protected. One through a server is inside SSH. */
export type DatabaseEncryption = 'verified' | 'own_certificate' | 'none'

/** What the user says about a connection. It never holds the password. */
export interface DatabaseDetails {
  name: string
  engine: 'mysql'
  reach: DatabaseReach
  /** Empty for a direct connection, and for one whose host was deleted. */
  hostId: HostId
  /** Where the database is, as seen from the server or from this computer. */
  address: string
  port: number
  encryption: DatabaseEncryption
  /** The path of a file, for a certificate of one's own. */
  certificate: string
  user: string
  /** Empty for all that the user can see. */
  database: string
  readOnly: boolean
  /** Whether agents know the connection and can read its rows. */
  agentAllowed: boolean
  /** Whether they read from a direct connection without asking. */
  agentReadsFreely: boolean
}

/** A saved connection. */
export interface DatabaseConnection extends DatabaseDetails {
  id: ConnectionId
  /** Whether the keyring has the password. */
  hasPassword: boolean
}

/** What answers at the other end, such as MySQL 8.4.3. */
export interface DatabaseServer {
  product: string
  version: string
}
