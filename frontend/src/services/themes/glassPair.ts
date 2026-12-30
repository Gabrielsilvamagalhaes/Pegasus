import type { Theme, ThemeId } from '../../types/themes/theme'
import { glassThemeIds } from './builtInThemes'

/** Whether it is one of the two that come with Pegasus. A copy of them has colors of its own. */
export function isOfGlassPair(id: ThemeId): boolean {
  return id === glassThemeIds.dark || id === glassThemeIds.light
}

/**
 * The themes with one card for dark and light glass: the chosen one of the two, or the dark.
 *
 * @example const cards = withOneGlass(store.themes, store.chosen.id)
 */
export function withOneGlass(themes: readonly Theme[], chosen: ThemeId): Theme[] {
  const shown = isOfGlassPair(chosen) ? chosen : glassThemeIds.dark
  return themes.filter(({ id }) => !isOfGlassPair(id) || id === shown)
}
