import { folderOf } from '../../services/files/filePath'
import type { EntryRow, TreeRow } from '../../types/files/folderTree'

/** What the keys of the tree act on. */
export interface TreeKeyTarget {
  rows(): readonly TreeRow[]
  /** The path of the current entry, empty for none. */
  current(): string
  select(path: string): void
  toggle(path: string): void
  open(row: EntryRow): void
  rename(row: EntryRow): void
  remove(row: EntryRow): void
  showMenu(row: EntryRow): void
}

const pageRows = 10

function entriesOf(target: TreeKeyTarget): EntryRow[] {
  return target.rows().filter((row): row is EntryRow => row.kind === 'entry')
}

/** Where a key goes from the entry at `index`, which is -1 when none is current. */
const moves: Partial<Record<string, (index: number, count: number) => number>> = {
  ArrowDown: (index) => index + 1,
  ArrowUp: (index) => (index < 0 ? 0 : index - 1),
  Home: () => 0,
  End: (_, count) => count - 1,
  PageDown: (index) => index + pageRows,
  PageUp: (index) => index - pageRows,
}

function goRight(target: TreeKeyTarget, row: EntryRow, next: EntryRow | undefined): void {
  if (row.entry.kind !== 'folder') return
  if (!row.isUnfolded) target.toggle(row.path)
  else if (next && next.level > row.level) target.select(next.path)
}

function goLeft(target: TreeKeyTarget, row: EntryRow): void {
  if (row.isUnfolded) target.toggle(row.path)
  else if (row.level > 1) target.select(folderOf(row.path))
}

function actionOf(target: TreeKeyTarget, event: KeyboardEvent): ((row: EntryRow) => void) | null {
  const { key, shiftKey } = event
  if (key === 'Enter' || key === ' ') return target.open
  if (key === 'F2') return target.rename
  if (key === 'Delete') return target.remove
  if (key === 'ContextMenu' || (key === 'F10' && shiftKey)) return target.showMenu
  return null
}

/**
 * Returns the listener for the keys of a tree: arrows, Home, End, page keys, Enter, F2,
 * Delete and the menu key. Keys with Ctrl, Alt or Meta are for the window.
 *
 * @example const onTreeKey = useTreeKeys({ rows, current, select, toggle, open, rename, remove, showMenu })
 */
export function useTreeKeys(target: TreeKeyTarget): (event: KeyboardEvent) => void {
  return (event) => {
    if (event.ctrlKey || event.altKey || event.metaKey) return
    const entries = entriesOf(target)
    const index = entries.findIndex((row) => row.path === target.current())
    const row = entries[index]
    const move = moves[event.key]
    const isSideways = event.key === 'ArrowRight' || event.key === 'ArrowLeft'
    const act = actionOf(target, event)
    if (!move && !isSideways && !act) return
    event.preventDefault()
    if (move) {
      const next = Math.max(0, Math.min(entries.length - 1, move(index, entries.length)))
      const reached = entries[next]
      if (reached) target.select(reached.path)
    } else if (row && act) act(row)
    else if (row && event.key === 'ArrowRight') goRight(target, row, entries[index + 1])
    else if (row) goLeft(target, row)
  }
}
