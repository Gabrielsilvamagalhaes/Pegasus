import { readCallFailure } from '../../services/callFailure'
import type { DatabaseService, OpenedDatabase } from '../../services/database/databaseService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import { databaseViewId, useViewTabStore } from '../../stores/tabs/useViewTabStore'
import type { ConnectionId } from '../../types/database/connection'
import type { DatabaseLink } from '../../types/database/document'
import { useFailureText } from '../useFailureText'
import { readLinkFailure } from './linkFailure'
import { useTableRows } from './useTableRows'

/** What opens and ends connections. */
export interface DatabaseLinks {
  /** Shows the connection in its tab and opens it, with null for the saved password. */
  connect(id: ConnectionId, password?: string | null, remembers?: boolean): Promise<void>
  /** Gives up an attempt. Changes that wait stay on screen. */
  cancel(link: DatabaseLink): void
  /** Ends the connection and closes its tab. */
  disconnect(id: ConnectionId): void
  loadTables(link: DatabaseLink, database: string): Promise<void>
  toggleDatabase(link: DatabaseLink, database: string): void
  setReadOnly(link: DatabaseLink, isReadOnly: boolean): Promise<void>
}

/** Ending one that is not there is no error, so this is unexpected. */
async function end(service: DatabaseService, id: ConnectionId): Promise<void> {
  try {
    await service.disconnect(id)
  } catch (error) {
    console.info(JSON.stringify({ event: 'database_disconnect_failed', reason: String(error) }))
  }
}

function tableLoader(service: DatabaseService): DatabaseLinks['loadTables'] {
  return async (link, database) => {
    const { tables } = link.lists[database] ?? { tables: [] }
    const show = (list: Partial<DatabaseLink['lists'][string]>) => {
      const shown = { tables, failure: null, isLoading: false, ...list }
      link.lists = { ...link.lists, [database]: shown }
    }
    show({ isLoading: true })
    try {
      show({ tables: await service.tables(link.id, database) })
    } catch (error) {
      show({ failure: readLinkFailure(link, error) })
    }
  }
}

/** The database of the settings, or the only one there is. */
function firstToShow(databases: readonly string[], chosen: string): string[] {
  if (databases.includes(chosen)) return [chosen]
  return databases.length === 1 ? [...databases] : []
}

/** What could not be read while the connection was lost. */
function failedReader(service: DatabaseService) {
  const rows = useTableRows(service)
  return (link: DatabaseLink) => {
    for (const open of link.documents) {
      if (open.kind === 'table' && open.failure) void rows.read(link, open)
    }
  }
}

function useOpened(service: DatabaseService, loadTables: DatabaseLinks['loadTables']) {
  const store = useDatabaseStore()
  const textOf = useFailureText()
  const readFailed = failedReader(service)
  return (link: DatabaseLink, { server, databases, passwordProblem }: OpenedDatabase) => {
    Object.assign(link, { state: 'open', failure: null, server, databases })
    link.notice = passwordProblem ? textOf(passwordProblem) : ''
    const expanded = link.expanded.filter((name) => databases.includes(name))
    const chosen = store.find(link.id)?.database ?? ''
    link.expanded = expanded.length ? expanded : firstToShow(databases, chosen)
    for (const name of link.expanded) void loadTables(link, name)
    readFailed(link)
  }
}

function useConnecting(
  service: DatabaseService,
  loadTables: DatabaseLinks['loadTables'],
): DatabaseLinks['connect'] {
  const store = useDatabaseStore()
  const viewTabs = useViewTabStore()
  const onOpened = useOpened(service, loadTables)
  return async (id, password = null, remembers = false) => {
    const link = store.linkOf(id)
    const attempt = ++link.attempts
    Object.assign(link, { state: 'connecting', failure: null, wasTyped: password !== null })
    viewTabs.open({ kind: 'database', connectionId: id })
    try {
      const opened = await service.connect(id, password, remembers)
      if (attempt !== link.attempts) return
      onOpened(link, opened)
      // Whether the keyring has the password may be another thing now.
      if (password !== null) await store.load(service)
    } catch (error) {
      if (attempt !== link.attempts) return
      Object.assign(link, { state: 'failed', failure: readCallFailure(error) })
    }
  }
}

function useReadOnlySwitch(service: DatabaseService): DatabaseLinks['setReadOnly'] {
  const store = useDatabaseStore()
  const textOf = useFailureText()
  return async (link, isReadOnly) => {
    try {
      await service.setReadOnly(link.id, isReadOnly)
      const saved = store.find(link.id)
      if (saved) store.put({ ...saved, readOnly: isReadOnly })
      link.notice = ''
    } catch (error) {
      link.notice = textOf(readCallFailure(error))
    }
  }
}

/**
 * Opens and ends the connections to databases, and lists their tables.
 *
 * @example const links = useDatabaseLinks(service); await links.connect(connection.id)
 */
export function useDatabaseLinks(service: DatabaseService): DatabaseLinks {
  const store = useDatabaseStore()
  const viewTabs = useViewTabStore()
  const loadTables = tableLoader(service)
  const disconnect = (id: ConnectionId) => {
    const link = store.links[id]
    if (link) link.attempts++
    store.dropLink(id)
    viewTabs.close(databaseViewId(id))
    void end(service, id)
  }
  return {
    connect: useConnecting(service, loadTables),
    disconnect,
    cancel: (link) => {
      if (!link.documents.length) return disconnect(link.id)
      link.attempts++
      link.state = 'lost'
      void end(service, link.id)
    },
    loadTables,
    toggleDatabase: (link, database) => {
      const isShown = link.expanded.includes(database)
      const others = link.expanded.filter((name) => name !== database)
      link.expanded = isShown ? others : [...others, database]
      if (!isShown) void loadTables(link, database)
    },
    setReadOnly: useReadOnlySwitch(service),
  }
}
