import type { FolderTree } from '../../types/files/folderTree'
import { childPath } from './filePath'

/** What there is to say about the name of a new entry before the server is asked. */
export interface NewNameVerdict {
  /** `incomplete` is on its way to a name, as "conf.d/" is. */
  state: 'fits' | 'incomplete' | 'invalid' | 'taken'
  /** The folders in the name that are known to be missing. */
  missing: string[]
}

const mostBytes = 255

function isName(name: string): boolean {
  if (name === '' || name === '.' || name === '..') return false
  return !name.includes('\0') && new TextEncoder().encode(name).length <= mostBytes
}

function stateOf(parts: readonly string[]): NewNameVerdict['state'] {
  const last = parts.at(-1)
  if (!last && parts.slice(0, -1).every(isName)) return 'incomplete'
  return parts.every(isName) ? 'fits' : 'invalid'
}

/** Whether a folder has a name, or null when what was read of it does not tell. */
function hasName(folders: FolderTree['folders'], folder: string, name: string): boolean | null {
  const read = folders.get(folder)
  if (!read || read.failure) return null
  if (read.entries.some((entry) => entry.name === name)) return true
  return read.isReading || read.isCut || read.unlisted ? null : false
}

/**
 * Checks the name of a new entry of `folder` against what was read of the server. Slashes
 * lead to folders in it, which the server creates when they are missing.
 *
 * @example checkNewName(tree.folders, '/etc/nginx', 'conf.d/a.conf').missing // ['conf.d']
 */
export function checkNewName(
  folders: FolderTree['folders'],
  folder: string,
  name: string,
): NewNameVerdict {
  const parts = name.split('/')
  const state = stateOf(parts)
  if (state !== 'fits') return { state, missing: [] }
  let reached = folder
  for (const [index, part] of parts.entries()) {
    const isLast = index === parts.length - 1
    const isThere = hasName(folders, reached, part)
    if (isLast && isThere) return { state: 'taken', missing: [] }
    if (!isLast && isThere === false) return { state, missing: parts.slice(index, -1) }
    reached = childPath(reached, part)
  }
  return { state, missing: [] }
}
