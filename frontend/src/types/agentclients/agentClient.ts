/** Identifies one connection of an agent. The backend creates it: mcp.ClientID in Go. */
export type AgentClientId = string

/** A connected agent. AgentClient in internal/app. */
export interface AgentClient {
  id: AgentClientId
  /** In milliseconds since 1970. */
  connectedAt: number
  /** How many open sessions it has. */
  sessions: number
}
