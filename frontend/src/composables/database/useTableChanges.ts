import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CallFailure } from '../../services/callFailure'
import type { DatabaseService } from '../../services/database/databaseService'
import { changeCount, changesOf, noEdits } from '../../services/database/tableEdits'
import type { DatabaseLink, TableDocument } from '../../types/database/document'
import { readLinkFailure } from './linkFailure'
import type { TableRows } from './useTableRows'

/** The way of the changes from the grid to the server. */
export interface TableChanges {
  /** Whether the user is looking at the SQL. */
  isReviewing: Ref<boolean>
  /** What would run, one statement a line. */
  script: ShallowRef<string>
  failure: ShallowRef<CallFailure | null>
  isApplying: Ref<boolean>
  review(): Promise<void>
  apply(): Promise<void>
  discard(): void
  /** Reads the rows again and leaves the changes marked over them. */
  loadAgain(): Promise<void>
}

const scriptOf = (statements: readonly string[], isWhole: boolean) =>
  (isWhole ? ['START TRANSACTION', ...statements, 'COMMIT'] : [...statements])
    .map((statement) => `${statement};`)
    .join('\n')

/** The parts that every step of the way needs. */
interface ChangesOnTheirWay {
  service: DatabaseService
  link: DatabaseLink
  table: TableDocument
  rows: TableRows
}

type ChangesState = Pick<TableChanges, 'isReviewing' | 'script' | 'failure' | 'isApplying'>

function reviewer({ service, link, table }: ChangesOnTheirWay, state: ChangesState) {
  return async () => {
    const { shape } = table
    if (!shape) return
    state.script.value = ''
    state.failure.value = null
    state.isReviewing.value = true
    try {
      const statements = await service.preview(link.id, table.ref, changesOf(table.edits, shape))
      state.script.value = scriptOf(statements, shape.hasTransactions)
    } catch (error) {
      state.failure.value = readLinkFailure(link, error)
    }
  }
}

function applier(
  { service, link, table, rows }: ChangesOnTheirWay,
  state: ChangesState,
  noticeOf: (count: number) => string,
) {
  return async () => {
    const { shape, edits } = table
    if (!shape || state.isApplying.value) return
    state.isApplying.value = true
    state.failure.value = null
    try {
      await service.apply(link.id, table.ref, changesOf(edits, shape))
      Object.assign(table, { edits: noEdits(), picked: null })
      link.notice = noticeOf(changeCount(edits))
      state.isReviewing.value = false
      void rows.read(link, table)
    } catch (error) {
      state.failure.value = readLinkFailure(link, error)
    } finally {
      state.isApplying.value = false
    }
  }
}

/**
 * Shows the changes of a table as SQL and applies them in one transaction. When that
 * fails they stay as they were typed.
 *
 * @example const changes = useTableChanges({ service, link, table, rows }); await changes.review()
 */
export function useTableChanges(way: ChangesOnTheirWay): TableChanges {
  const { t } = useI18n()
  const { link, table, rows } = way
  const state: ChangesState = {
    isReviewing: ref(false),
    script: shallowRef(''),
    failure: shallowRef<CallFailure | null>(null),
    isApplying: ref(false),
  }
  return {
    ...state,
    review: reviewer(way, state),
    apply: applier(way, state, (count) => t('database.changes.applied', count)),
    discard: () => {
      Object.assign(table, { edits: noEdits(), picked: null })
    },
    loadAgain: async () => {
      state.isReviewing.value = false
      const gone = await rows.readAgain(link, table)
      link.notice = gone ? t('database.changes.gone', gone) : ''
    },
  }
}
