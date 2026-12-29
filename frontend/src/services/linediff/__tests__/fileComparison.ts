import type { DiffLine, FileComparison } from '../../../types/linediff/lineDiff'

const plain = { cut: 0, noBreak: false }
const lines: DiffLine[] = [
  { kind: 'same', old: 39, new: 39, text: 'server {', ...plain },
  { kind: 'removed', old: 40, new: 0, text: '\tlisten 80;', ...plain },
  { kind: 'added', old: 0, new: 40, text: '\tlisten 443;', ...plain },
]

/** One line replaced by another after 38 without a change, with `over` applied. */
export function fileComparison(over: Partial<FileComparison> = {}): FileComparison {
  const hunks = [{ skipped: 38, lines }]
  const diff = { added: 1, removed: 1, hunks, skipped: 0, omitted: 0 }
  return { outcome: 'lines', beforeSize: 100, afterSize: 101, diff, ...over }
}
