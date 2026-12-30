import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeDatabaseService } from '../../../services/database/__tests__/FakeDatabaseService'
import { databaseServiceKey } from '../../../services/database/databaseService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { useDatabaseStore } from '../../../stores/database/useDatabaseStore'
import type { DatabaseConnection } from '../../../types/database/connection'
import type { QueryDocument, TableDocument } from '../../../types/database/document'
import { useDatabaseDocuments } from '../useDatabaseDocuments'
import { useDatabaseLinks } from '../useDatabaseLinks'

/** The table `orders` of the fake. */
export const ordersRef = { database: 'shop', name: 'orders' }

/** Runs a composable in a component, where translations and the services are. */
export function inDatabases<T>(service: FakeDatabaseService, compose: () => T) {
  const clipboard = new FakeTerminalClipboard()
  let made: T | undefined
  mount(
    defineComponent(() => {
      made = compose()
      return () => null
    }),
    {
      global: {
        plugins: [createTranslations()],
        provide: {
          [databaseServiceKey as symbol]: service,
          [terminalClipboardKey as symbol]: clipboard,
        },
      },
    },
  )
  return { made: made as T, clipboard }
}

/** Opens the connections, and gives what a test needs of the first one. */
export async function openedDatabase(saved: DatabaseConnection[]) {
  const service = new FakeDatabaseService(saved)
  const store = useDatabaseStore()
  await store.load(service)
  const { made } = inDatabases(service, () => ({
    links: useDatabaseLinks(service),
    documents: useDatabaseDocuments(service),
  }))
  for (const { id } of saved) await made.links.connect(id)
  await flushPromises()
  const link = store.linkOf(saved[0]?.id ?? '')
  async function openOrders(): Promise<TableDocument> {
    made.documents.showTable(link, ordersRef)
    await flushPromises()
    return link.documents.find(({ kind }) => kind === 'table') as TableDocument
  }
  function openQuery(): QueryDocument {
    made.documents.addQuery(link)
    return link.documents.at(-1) as QueryDocument
  }
  return { service, store, link, openOrders, openQuery, ...made }
}
