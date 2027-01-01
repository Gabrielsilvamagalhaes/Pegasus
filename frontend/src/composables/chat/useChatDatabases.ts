import { watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DatabaseService } from '../../services/database/databaseService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { databaseViewId } from '../../stores/tabs/useViewTabStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { ChatItem } from '../../types/chat/chat'
import type { ConnectionId } from '../../types/database/connection'
import { useDatabaseDocuments } from '../database/useDatabaseDocuments'
import { useDatabaseLinks } from '../database/useDatabaseLinks'
import { coveringChat } from './useSessionReveal'

/** What the chat knows of the databases its lines are about. */
export interface ChatDatabases {
  /** The name of a connection, or "a database" for one that was deleted. */
  nameOf(id: ConnectionId): string
  /** Whether the connection of a query is still saved. */
  canOpen(item: ChatItem): boolean
  /** Opens a query in Databases, and does not run it. */
  open(item: ChatItem): void
}

function useQueryOpening(service: DatabaseService, target: Window): ChatDatabases['open'] {
  const store = useDatabaseStore()
  const panel = useChatPanelStore()
  const tabs = useTabStore()
  const links = useDatabaseLinks(service)
  const documents = useDatabaseDocuments(service)
  return ({ connectionId, text, database }) => {
    if (!store.links[connectionId]) void links.connect(connectionId)
    const link = store.linkOf(connectionId)
    const named = database || (store.find(connectionId)?.database ?? '')
    documents.showQuery(link, { text, database: named, savedId: null })
    tabs.showView(databaseViewId(connectionId))
    if (target.matchMedia(coveringChat).matches) panel.isOpen = false
  }
}

/**
 * Names the databases in the lines of the chat and opens their queries. The connections
 * are read once a line is about one that is not known: the sidebar may not have shown them.
 *
 * @example const databases = useChatDatabases(inject(databaseServiceKey, null), () => chat.items)
 */
export function useChatDatabases(
  service: DatabaseService | null,
  items: () => readonly ChatItem[],
  target: Window = window,
): ChatDatabases {
  const { t } = useI18n()
  const store = useDatabaseStore()
  const unknownIds = () =>
    items()
      .map(({ connectionId }) => connectionId)
      .filter((id) => id && !store.find(id))
  watch(
    () => [...new Set(unknownIds())].sort().join(' '),
    (ids) => ids && service && void store.load(service),
    { immediate: true },
  )
  return {
    nameOf: (id) => store.find(id)?.name ?? t('database.agent.someDatabase'),
    canOpen: ({ connectionId }) => !!service && store.find(connectionId) !== null,
    open: service ? useQueryOpening(service, target) : () => {},
  }
}
