import type { DiffLine, FileComparison, LineDiff } from '../../types/linediff/lineDiff'

/** A comparison as Go sends it: a list without items may be null. */
export type SentComparison = Omit<FileComparison, 'outcome' | 'diff'> & {
  outcome: string
  diff: Omit<LineDiff, 'hunks'> & { hunks: SentHunk[] | null }
}

interface SentHunk {
  skipped: number
  lines: (Omit<DiffLine, 'kind'> & { kind: string })[] | null
}

const outcomes = ['lines', 'not_text', 'not_kept'] as const
const kinds = ['same', 'added', 'removed'] as const

/**
 * Reads a comparison of the backend. A value that this version does not know reads as one
 * that cannot be shown, and never as a file without changes.
 *
 * @example const comparison = readComparison(await bindings.AgentChangeDifference(id))
 */
export function readComparison(sent: SentComparison): FileComparison {
  const hunks = (sent.diff.hunks ?? []).map(({ skipped, lines }) => ({
    skipped,
    lines: (lines ?? []).map((line) => ({
      ...line,
      kind: kinds.find((known) => known === line.kind) ?? 'added',
    })),
  }))
  const outcome = outcomes.find((known) => known === sent.outcome) ?? 'not_kept'
  return { ...sent, outcome, diff: { ...sent.diff, hunks } }
}
