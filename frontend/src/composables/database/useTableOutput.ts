import { useI18n } from 'vue-i18n'
import type { DatabaseService } from '../../services/database/databaseService'
import type { DatabaseLink, TableDocument } from '../../types/database/document'
import { type NoticedWork, useNoticedWork } from './useNoticedWork'
import { sentSelection } from './useTableRows'

/** What leaves an open table for a file or the clipboard. */
export interface TableOutput extends Pick<NoticedWork, 'copyText'> {
  /** Saves all rows of the filter as CSV, where the user says. */
  saveRows(): Promise<void>
  copyCreateStatement(): Promise<void>
}

/**
 * Saves and copies what an open table has.
 *
 * @example const output = useTableOutput(service, link, table); await output.saveRows()
 */
export function useTableOutput(
  service: DatabaseService,
  link: DatabaseLink,
  table: TableDocument,
): TableOutput {
  const { t } = useI18n()
  const { noted, copyText } = useNoticedWork(link)
  return {
    copyText,
    saveRows: () =>
      noted(async () => {
        const selection = sentSelection(table.selection)
        const isSaved = await service.saveRows(link.id, table.ref, selection)
        return isSaved ? t('database.table.saved') : ''
      }),
    copyCreateStatement: async () => {
      let statement = ''
      await noted(async () => {
        statement = await service.createStatement(link.id, table.ref)
        return ''
      })
      if (statement) await copyText(statement)
    },
  }
}
