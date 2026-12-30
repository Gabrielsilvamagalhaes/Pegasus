import { defineStore } from 'pinia'
import { type ShallowRef, shallowReactive, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DatabaseService } from '../../services/database/databaseService'
import { changeCount } from '../../services/database/tableEdits'
import type { ConnectionId, DatabaseConnection } from '../../types/database/connection'
import type { DatabaseLink, TableDocument } from '../../types/database/document'

/** What the user wants to close while changes wait in it: a table, or the connection. */
export interface DatabaseLeaving {
  link: DatabaseLink
  document: TableDocument | null
}

/** The saved connections, and those in use. */
export interface DatabaseStore {
  connections: ShallowRef<DatabaseConnection[]>
  /** Why the connections could not be read. */
  failure: ShallowRef<CallFailure | null>
  /** The connection in the form, where `connection: null` is a new one. */
  editing: ShallowRef<{ connection: DatabaseConnection | null } | null>
  links: ShallowRef<Record<ConnectionId, DatabaseLink>>
  /** Waits for the user to agree to lose changes. */
  leaving: ShallowRef<DatabaseLeaving | null>
  load(service: DatabaseService): Promise<void>
  find(id: ConnectionId): DatabaseConnection | null
  /** Puts a connection that was saved in the list, in its place by name. */
  put(connection: DatabaseConnection): void
  forget(id: ConnectionId): void
  /** Returns the link of a connection, and makes one if it has none. */
  linkOf(id: ConnectionId): DatabaseLink
  dropLink(id: ConnectionId): void
}

function newLink(id: ConnectionId): DatabaseLink {
  return shallowReactive({
    id,
    state: 'connecting',
    failure: null,
    wasTyped: false,
    server: null,
    databases: [],
    expanded: [],
    lists: {},
    documents: [],
    shownId: '',
    notice: '',
    attempts: 0,
    created: 0,
  })
}

/**
 * Counts what waits to be applied in all tables of a connection.
 *
 * @example if (waitingChanges(link)) askFirst()
 */
export function waitingChanges({ documents }: DatabaseLink): number {
  return documents.reduce(
    (sum, open) => (open.kind === 'table' ? sum + changeCount(open.edits) : sum),
    0,
  )
}

type Links = DatabaseStore['links']

function linkActions(links: Links): Pick<DatabaseStore, 'linkOf' | 'dropLink'> {
  return {
    linkOf: (id) => {
      const link = links.value[id] ?? newLink(id)
      if (!links.value[id]) links.value = { ...links.value, [id]: link }
      return link
    },
    dropLink: (id) => {
      const { [id]: _, ...others } = links.value
      links.value = others
    },
  }
}

function listActions(
  connections: DatabaseStore['connections'],
  failure: DatabaseStore['failure'],
): Pick<DatabaseStore, 'load' | 'find' | 'put' | 'forget'> {
  const without = (id: ConnectionId) => connections.value.filter((saved) => saved.id !== id)
  return {
    load: async (service) => {
      failure.value = null
      try {
        connections.value = await service.list()
      } catch (error) {
        failure.value = readCallFailure(error)
      }
    },
    find: (id) => connections.value.find((saved) => saved.id === id) ?? null,
    put: (connection) => {
      const all = [...without(connection.id), connection]
      connections.value = all.sort((one, other) => one.name.localeCompare(other.name))
    },
    forget: (id) => {
      connections.value = without(id)
    },
  }
}

/**
 * The databases of the user. What is open of one stays while its connection is lost, so
 * that no change is.
 *
 * @example const store = useDatabaseStore(); await store.load(service)
 */
export const useDatabaseStore = defineStore('databases', (): DatabaseStore => {
  const connections = shallowRef<DatabaseConnection[]>([])
  const failure = shallowRef<CallFailure | null>(null)
  const links = shallowRef<Record<ConnectionId, DatabaseLink>>({})
  return {
    connections,
    failure,
    links,
    editing: shallowRef(null),
    leaving: shallowRef(null),
    ...listActions(connections, failure),
    ...linkActions(links),
  }
})
