import { type ComputedRef, computed } from 'vue'
import type { DatabaseService } from '../../services/database/databaseService'
import type { QueryBookService } from '../../services/database/queryBookService'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import type { DatabaseLink, QueryDocument } from '../../types/database/document'
import { useNoticedWork } from './useNoticedWork'
import { useSavedQueries } from './useSavedQueries'

/** How a tab stands to the saved queries: of none, as one of them, or with changes to it. */
export type QueryKeeping = 'new' | 'saved' | 'edited'

/** What saves the query of a tab. */
export interface QuerySaving {
  keeping: ComputedRef<QueryKeeping>
  /** Nothing is written yet. */
  isBlank: ComputedRef<boolean>
  /** Asks for the name of a new saved query, which the tab then is of. */
  askName(): void
  saveChanges(): Promise<void>
  /** Does what Ctrl+S means now. */
  saveByKey(): void
}

/**
 * Saves the query of a tab, from its bar and its editor.
 *
 * @example const saving = useQuerySaving(book, service, link, query); saving.saveByKey()
 */
export function useQuerySaving(
  book: QueryBookService,
  service: DatabaseService,
  link: DatabaseLink,
  query: QueryDocument,
): QuerySaving {
  const store = useQueryBookStore()
  const saved = useSavedQueries(book, service)
  const { noted } = useNoticedWork(link)
  const isBlank = computed(() => !query.text.trim())
  const keeping = computed((): QueryKeeping => {
    if (!store.savedOf(link.id, query)) return 'new'
    return store.isEdited(link.id, query) ? 'edited' : 'saved'
  })
  const askName = () => {
    const details = { name: '', text: query.text, database: query.database, inAll: false }
    store.question = { kind: 'save', link, id: null, details, query }
  }
  const saveChanges = () =>
    noted(async () => {
      await saved.saveChanges(link, query)
      return link.notice
    })
  return {
    keeping,
    isBlank,
    askName,
    saveChanges,
    saveByKey: () => {
      if (isBlank.value || keeping.value === 'saved') return
      if (keeping.value === 'new') askName()
      else void saveChanges()
    },
  }
}
