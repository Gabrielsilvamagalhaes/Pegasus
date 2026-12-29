import type { FileEntry } from '../../types/files/files'

// One for all: making a collator costs more than sorting a folder with it.
const names = new Intl.Collator('en', { numeric: true, sensitivity: 'base' })

function compareEntries(one: FileEntry, other: FileEntry): number {
  const folders = Number(other.kind === 'folder') - Number(one.kind === 'folder')
  if (folders) return folders
  return names.compare(one.name, other.name) || (one.name < other.name ? -1 : 1)
}

/**
 * Folders first, then by name the way people read it: "a2" before "a10", and "B" after
 * "a".
 *
 * @example inReadingOrder(listing.entries)
 */
export function inReadingOrder(entries: readonly FileEntry[]): FileEntry[] {
  return [...entries].sort(compareEntries)
}
