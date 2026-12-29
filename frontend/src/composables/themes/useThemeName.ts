import { useI18n } from 'vue-i18n'
import type { Theme } from '../../types/themes/theme'

/**
 * What a theme is called: the user's own word for one of theirs, a translated name for one
 * that comes with Pegasus.
 *
 * @example const nameOf = useThemeName(); nameOf(store.chosen) // 'Nord'
 */
export function useThemeName(): (theme: Theme) => string {
  const { t } = useI18n()
  return ({ id, name }) => name || t(`themes.names.${id}`)
}
