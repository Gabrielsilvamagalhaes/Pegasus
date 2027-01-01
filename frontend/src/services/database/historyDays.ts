import type { RememberedRun } from '../../types/database/queryBook'

/** The queries of one day in the history. */
export interface HistoryDay {
  /** A day before yesterday is known by its date. */
  kind: 'today' | 'yesterday' | 'earlier'
  /** When the day began, in milliseconds since 1970. */
  start: number
  runs: RememberedRun[]
}

/** The constructor takes days before the first of a month, and knows clock changes. */
function startOfDay(at: number, daysBefore = 0): number {
  const day = new Date(at)
  return new Date(day.getFullYear(), day.getMonth(), day.getDate() - daysBefore).getTime()
}

/**
 * Groups queries, the latest first, by the day they ran.
 *
 * @example historyDays(runs, Date.now()) // [{ kind: 'today', start, runs: [...] }, ...]
 */
export function historyDays(runs: readonly RememberedRun[], now: number): HistoryDay[] {
  const [today, yesterday] = [startOfDay(now), startOfDay(now, 1)]
  const days: HistoryDay[] = []
  for (const run of runs) {
    const start = startOfDay(run.ranAt)
    const last = days.at(-1)
    if (last?.start === start) last.runs.push(run)
    else if (start === today) days.push({ kind: 'today', start, runs: [run] })
    else days.push({ kind: start === yesterday ? 'yesterday' : 'earlier', start, runs: [run] })
  }
  return days
}

/**
 * Finds the queries with a text in them, or in their database or the error they gave.
 *
 * @example runsWith(runs, 'orders')
 */
export function runsWith(runs: readonly RememberedRun[], search: string): RememberedRun[] {
  const typed = search.trim().toLowerCase()
  return runs.filter(({ text, database, message }) =>
    `${text}\n${database}\n${message}`.toLowerCase().includes(typed),
  )
}
