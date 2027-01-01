import { useI18n } from 'vue-i18n'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import type { ViewTab } from '../../types/tabs/viewTab'

/**
 * Names a tab that shows something other than a session.
 *
 * @example const nameOf = useViewName(); nameOf(view) // 'Audit log'
 */
export function useViewName(): (view: ViewTab) => string {
  const { t } = useI18n()
  const databases = useDatabaseStore()
  return (view) => {
    if (view.kind === 'database') return databases.find(view.connectionId)?.name ?? ''
    return view.kind === 'monitoring' ? view.server.name : t(`activity.${view.kind}.title`)
  }
}
