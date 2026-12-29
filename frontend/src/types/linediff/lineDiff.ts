/** On which side of a comparison a line is. */
export type DiffLineKind = 'same' | 'added' | 'removed'

/** One line, without its line end. Its numbers count from 1, and are 0 where it is not. */
export interface DiffLine {
  kind: DiffLineKind
  old: number
  new: number
  text: string
  /** How many bytes at the end of a long line are left out. */
  cut: number
  /** Whether it is a last line that does not end with a line end. */
  noBreak: boolean
}

/** A stretch of lines with changes, after `skipped` lines that have none. */
export interface DiffHunk {
  skipped: number
  lines: DiffLine[]
}

/** How one text became another. */
export interface LineDiff {
  added: number
  removed: number
  hunks: DiffHunk[]
  /** How many lines without a change follow the last hunk. */
  skipped: number
  /** How many lines of a very long difference are left out. */
  omitted: number
}

/** How a file changed. A file that is not there has the size -1. */
export interface FileComparison {
  outcome: 'lines' | 'not_text' | 'not_kept'
  beforeSize: number
  afterSize: number
  /** Without lines unless `outcome` is `lines`. */
  diff: LineDiff
}
