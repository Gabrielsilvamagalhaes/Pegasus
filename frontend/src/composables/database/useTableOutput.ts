import { useI18n } from 'vue-i18n'
import type { DatabaseService } from '../../services/database/databaseService'
import type { DatabaseLink, TableDocument } from '../../types/database/document'
import type { FileFormat } from '../../types/database/table'
import { type NoticedWork, useNoticedWork } from './useNoticedWork'
import { sentSelection } from './useTableRows'

/** What leaves an open table for a file or the clipboard. */
export interface TableOutput extends Pick<NoticedWork, 'copyText'> {
  /** Saves all rows of the filter, where the user says. */
  saveRows(format: FileFormat): Promise<void>
  copyCreateStatement(): Promise<void>
}

/**
 * Saves and copies what an open table has.
 *
 * @example const output = useTableOutput(service, link, table); await output.saveRows('json')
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
    saveRows: (format) =>
      noted(async () => {
        const selection = sentSelection(table.selection)
        const name = await service.saveRows(link.id, table.ref, selection, format)
        return name ? t('database.saving.saved', { name }) : ''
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
