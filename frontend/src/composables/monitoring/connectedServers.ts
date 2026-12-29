import type { SessionTab } from '../../types/tabs/tab'
import type { ServerPlace } from '../../types/tabs/viewTab'
import type { TerminalTarget } from '../../types/terminal/terminal'

/**
 * Whether two targets are the same user on the same server.
 *
 * @example tabs.filter((tab) => isSameServer(tab, server))
 */
export function isSameServer(a: TerminalTarget, b: TerminalTarget): boolean {
  return a.address === b.address && a.port === b.port && a.user === b.user
}

/**
 * The servers that have a live tab, each once, in the order of the tabs.
 *
 * @example const servers = connectedServers(useTabStore().tabs)
 */
export function connectedServers(tabs: readonly SessionTab[]): ServerPlace[] {
  const servers: ServerPlace[] = []
  for (const { endReason, label, address, port, user } of tabs) {
    const target = { address, port, user }
    if (endReason || servers.some((known) => isSameServer(known, target))) continue
    servers.push({ ...target, name: label || `${user}@${address}:${port}` })
  }
  return servers
}
