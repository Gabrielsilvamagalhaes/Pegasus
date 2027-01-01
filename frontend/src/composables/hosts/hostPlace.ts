import type { Host } from '../../types/hosts/host'
import type { LiveSession } from '../../types/terminal/terminal'

/** What a saved host says about a session on it. */
export type HostPlace = Pick<LiveSession, 'label' | 'address' | 'port' | 'user'>

/**
 * The name and the address of a host as they are now: it may have been edited since a tab
 * was opened on it, and the backend connects to what it is now.
 *
 * @example { ...tab, ...hostPlace(hosts, tab.hostId) }
 */
export function hostPlace(hosts: readonly Host[], hostId: string): HostPlace | undefined {
  const saved = hosts.find((host) => host.id === hostId)
  if (!saved) return undefined
  const { name: label, address, port, user } = saved
  return { label, address, port, user }
}
