import type { DatabaseService } from '../../services/database/databaseService'
import { changeCount } from '../../services/database/tableEdits'
import { useDatabaseStore, waitingChanges } from '../../stores/database/useDatabaseStore'
import type { ConnectionId } from '../../types/database/connection'
import type { DatabaseDocument, DatabaseLink } from '../../types/database/document'
import { useDatabaseDocuments } from './useDatabaseDocuments'
import { useDatabaseLinks } from './useDatabaseLinks'

/** What the buttons that close something of a database call. */
export interface DatabaseLeavingActions {
  disconnect(id: ConnectionId): void
  closeDocument(link: DatabaseLink, document: DatabaseDocument): void
  /** Closes what waits for the user, with its changes. */
  confirm(): void
}

/**
 * Closes tables and connections. While changes wait in one it asks first, through
 * UnappliedChangesDialog.
 *
 * @example const leaving = useDatabaseLeaving(service); leaving.disconnect(link.id)
 */
export function useDatabaseLeaving(service: DatabaseService): DatabaseLeavingActions {
  const store = useDatabaseStore()
  const links = useDatabaseLinks(service)
  const documents = useDatabaseDocuments(service)
  return {
    disconnect: (id) => {
      const link = store.links[id]
      if (link && waitingChanges(link)) store.leaving = { link, document: null }
      else links.disconnect(id)
    },
    closeDocument: (link, document) => {
      const isWaiting = document.kind === 'table' && changeCount(document.edits) > 0
      if (isWaiting) store.leaving = { link, document }
      else documents.close(link, document)
    },
    confirm: () => {
      const { leaving } = store
      store.leaving = null
      if (leaving?.document) documents.close(leaving.link, leaving.document)
      else if (leaving) links.disconnect(leaving.link.id)
    },
  }
}
