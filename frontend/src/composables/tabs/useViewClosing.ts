import { inject } from 'vue'
import { databaseServiceKey } from '../../services/database/databaseService'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import type { ViewId } from '../../types/tabs/viewTab'
import { useDatabaseLeaving } from '../database/useDatabaseLeaving'

/**
 * Returns what a button that closes the tab of a view calls. That of a database ends its
 * connection too, and asks first while changes wait in it.
 *
 * @example const closeView = useViewClosing(); closeView(view.viewId)
 */
export function useViewClosing(): (viewId: ViewId) => void {
  const viewTabs = useViewTabStore()
  const service = inject(databaseServiceKey, null)
  const leaving = service && useDatabaseLeaving(service)
  return (viewId) => {
    const view = viewTabs.views.find((known) => known.viewId === viewId)
    if (view?.kind === 'database' && leaving) leaving.disconnect(view.connectionId)
    else viewTabs.close(viewId)
  }
}
