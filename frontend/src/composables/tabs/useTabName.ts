import { useI18n } from 'vue-i18n'
import type { SessionTab } from '../../types/tabs/tab'

/**
 * Names a tab by what it is: the container it is in, its saved host, or its target.
 *
 * @example const ownNameOf = useOwnTabName(); ownNameOf(tab) // 'web-prod-1'
 */
export function useOwnTabName(): (tab: SessionTab) => string {
  const { t } = useI18n()
  return (tab) => tab.program?.name || tab.label || t('tabs.bar.target', { ...tab })
}

/**
 * Names a tab as the user sees it: by the name they gave it, or by what it is.
 *
 * @example const nameOf = useTabName(); nameOf(tab) // 'Checkout errors'
 */
export function useTabName(): (tab: SessionTab) => string {
  const ownNameOf = useOwnTabName()
  return (tab) => tab.customName || ownNameOf(tab)
}
