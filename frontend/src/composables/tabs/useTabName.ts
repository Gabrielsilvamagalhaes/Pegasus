import { useI18n } from 'vue-i18n'
import type { SessionTab } from '../../types/tabs/tab'

/**
 * Names a tab: by the container it is in, by its saved host, or by its target.
 *
 * @example const nameOf = useTabName(); nameOf(tab) // 'web-prod-1'
 */
export function useTabName(): (tab: SessionTab) => string {
  const { t } = useI18n()
  return (tab) => tab.program?.name || tab.label || t('tabs.bar.target', { ...tab })
}
