import { shownText } from '../../services/files/shownText'
import type { AgentChange } from '../../types/agentchanges/agentChange'

/**
 * The name of a file, safe to show.
 *
 * @example fileNameOf('/etc/nginx/nginx.conf') // 'nginx.conf'
 */
export function fileNameOf(path: string): string {
  return shownText(path.slice(path.lastIndexOf('/') + 1))
}

/**
 * The folder of a file, safe to show.
 *
 * @example folderOf('/etc/nginx/nginx.conf') // '/etc/nginx'
 */
export function folderOf(path: string): string {
  return shownText(path.slice(0, path.lastIndexOf('/')) || '/')
}

/**
 * The key of the sentence on what undo or redo does to this change, or why it cannot.
 *
 * @example t(`agentchanges.status.${statusOf(change)}`)
 */
export function statusOf(change: AgentChange): string {
  if (change.missing) return `missing.${change.missing}`
  if (!change.canTurn) return 'missing.unreadable'
  if (change.reach === 'gone') return 'gone'
  if (change.undone) return change.created ? 'undoneCreated' : 'undone'
  if (change.reach === 'saved') return 'notConnected'
  return change.created ? 'created' : 'replaced'
}
