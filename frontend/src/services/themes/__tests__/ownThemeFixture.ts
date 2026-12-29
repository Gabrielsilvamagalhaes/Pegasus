import type { Theme } from '../../../types/themes/theme'
import { builtInThemes } from '../builtInThemes'

/** A theme that the user made from the one of Pegasus. */
export function ownTheme(change: Partial<Theme> = {}): Theme {
  const pegasus = builtInThemes[0]
  if (!pegasus) throw new Error('no built-in theme; expected at least one')
  return { ...pegasus, id: 'own-1', name: 'Mine', ...change }
}
