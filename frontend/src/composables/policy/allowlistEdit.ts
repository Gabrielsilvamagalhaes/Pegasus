import type { AllowlistEntry } from '../../types/policy/hostPolicy'

/**
 * Applies what the user changed between `shown` and `typed` to the list as it is stored
 * by now. Another login costs a host the lines that were only for it, and an edit made
 * in the same save must not bring those back (issue #15).
 *
 * @example editedAllowlist(['ls'], ['ls', 'make test'], ['ls', 'uptime']) // ['ls', 'uptime']
 */
export function editedAllowlist(
  stored: readonly AllowlistEntry[],
  shown: readonly AllowlistEntry[],
  typed: readonly AllowlistEntry[],
): AllowlistEntry[] {
  const isDropped = (entry: AllowlistEntry) => shown.includes(entry) && !stored.includes(entry)
  return typed.filter((entry) => !isDropped(entry))
}
