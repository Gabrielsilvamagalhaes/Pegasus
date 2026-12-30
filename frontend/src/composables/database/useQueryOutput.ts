import { useI18n } from 'vue-i18n'
import type { DatabaseService } from '../../services/database/databaseService'
import type { DatabaseLink, QueryDocument } from '../../types/database/document'
import type { FileFormat } from '../../types/database/table'
import { type NoticedWork, useNoticedWork } from './useNoticedWork'
import { queryOf } from './useQueryRuns'

/** What leaves the result of a query for a file or the clipboard. */
export interface QueryOutput extends Pick<NoticedWork, 'copyText'> {
  /** Saves all rows, where the user says. The last statement runs again. */
  saveResult(format: FileFormat): Promise<void>
}

/**
 * Saves and copies the result of a query.
 *
 * @example const output = useQueryOutput(service, link, query); await output.saveResult('json')
 */
export function useQueryOutput(
  service: DatabaseService,
  link: DatabaseLink,
  query: QueryDocument,
): QueryOutput {
  const { t } = useI18n()
  const { noted, copyText } = useNoticedWork(link)
  return {
    copyText,
    saveResult: (format) =>
      noted(async () => {
        const sent = queryOf(query, query.ran, { onlyLast: true })
        const name = await service.saveResult(link.id, query.id, sent, format)
        return name ? t('database.saving.saved', { name }) : ''
      }),
  }
}
