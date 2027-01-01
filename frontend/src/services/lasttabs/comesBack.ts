import type { SessionTab } from '../../types/tabs/tab'

/**
 * Whether a tab comes back the next time. Those of the agent and of containers do not.
 *
 * @example tabs.filter(comesBack)
 */
export function comesBack({ opener, program }: SessionTab): boolean {
  return opener === 'user' && !program
}
