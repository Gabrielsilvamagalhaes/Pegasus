import { type ChangeKind, changeKinds, type VersionNews } from '../../types/update/update'

/** The first changes of an update, for a place too small for all of them. */
export interface UpdateHighlights {
  changes: { kind: ChangeKind; title: string }[]
  /** How many changes are left out. */
  more: number
}

const shownAtMost = 3

/**
 * Chooses what to tell first: what is new, then what is improved, then what is fixed, each
 * from the newest version on.
 *
 * @example highlightsOf(state.news).changes[0]?.title // 'Copy whole folders'
 */
export function highlightsOf(news: readonly VersionNews[]): UpdateHighlights {
  const all = news.flatMap((version) => version.changes)
  const ordered = changeKinds.flatMap((kind) => all.filter((change) => change.kind === kind))
  const changes = ordered.slice(0, shownAtMost).map(({ kind, title }) => ({ kind, title }))
  return { changes, more: all.length - changes.length }
}
