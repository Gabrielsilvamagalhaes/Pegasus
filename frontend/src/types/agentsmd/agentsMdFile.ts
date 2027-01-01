import type { HostId } from '../hosts/host'

/** The AGENTS.md of a host: the rules of the user that every agent reads before it works there. */
export interface AgentsMdFile {
  hostId: HostId
  hostName: string
  /** Where the file is on this computer, or would be. */
  path: string
  /** Empty when the host has none. */
  text: string
  /** Tells one content from another. */
  version: string
}

/** The host whose file is open in the editor. */
export interface AgentsMdHost {
  id: HostId
  name: string
}

/** The longest file an agent gets. MaxBytes in internal/agentsmd. */
export const maxAgentsMdBytes = 16 * 1024
