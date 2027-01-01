import { defineStore } from 'pinia'
import { type ShallowRef, shallowRef } from 'vue'
import type { ConnectionId } from '../../types/database/connection'
import type { ViewId, ViewTab, WindowView } from '../../types/tabs/viewTab'
import type { TerminalTarget } from '../../types/terminal/terminal'
import { useTabStore } from './useTabStore'

/** The tabs that show something other than a session. */
export interface ViewTabStore {
  /** In the order they were opened. */
  views: ShallowRef<ViewTab[]>
  /** Shows the view, in the tab it has or in a new one. */
  open(view: WindowView): void
  /** Removes the tab. What was under it comes back if it was in front. */
  close(viewId: ViewId): void
}

/**
 * The ID of the view of a connection to a database.
 *
 * @example viewTabs.close(databaseViewId(link.id))
 */
export function databaseViewId(connectionId: ConnectionId): ViewId {
  return `database ${connectionId}`
}

/**
 * The ID of the view with the monitoring of a server.
 *
 * @example tabs.activeViewId === monitoringViewId(alert.server)
 */
export function monitoringViewId({ user, address, port }: TerminalTarget): ViewId {
  return `monitoring ${user}@${address}:${port}`
}

function idOf(view: WindowView): ViewId {
  if (view.kind === 'database') return databaseViewId(view.connectionId)
  return view.kind === 'monitoring' ? monitoringViewId(view.server) : view.kind
}

/**
 * Approvals, the audit log, the monitoring of servers and the open databases, each in a
 * tab of its own.
 *
 * @example useViewTabStore().open({ kind: 'audit' })
 */
export const useViewTabStore = defineStore('viewTabs', (): ViewTabStore => {
  const views = shallowRef<ViewTab[]>([])
  const tabs = useTabStore()
  return {
    views,
    open: (view) => {
      const viewId = idOf(view)
      if (!views.value.some((known) => known.viewId === viewId)) {
        views.value = [...views.value, { ...view, viewId }]
        tabs.order = [...tabs.order, viewId]
      }
      tabs.showView(viewId)
    },
    close: (viewId) => {
      views.value = views.value.filter((view) => view.viewId !== viewId)
      tabs.order = tabs.order.filter((key) => key !== viewId)
      if (tabs.activeViewId === viewId) tabs.leaveView()
    },
  }
})
