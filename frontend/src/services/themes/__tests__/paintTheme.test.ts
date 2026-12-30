import { expect, test } from 'vitest'
import type { Theme } from '../../../types/themes/theme'
import { builtInThemes, glassThemeIds, pegasusThemeId } from '../builtInThemes'
import { paintTheme } from '../paintTheme'

const themeOf = (id: string) => builtInThemes.find((theme) => theme.id === id) as Theme

test('says what the window is made of', () => {
  const root = document.createElement('div')
  paintTheme(root, themeOf(glassThemeIds.light))
  expect(root.dataset).toMatchObject({ material: 'glass', light: 'light' })
  // For the parts of a glass window that nothing may show through.
  expect(root.style.getPropertyValue('--solid-surface')).toBe(
    themeOf(glassThemeIds.light).window.surface,
  )
  paintTheme(root, themeOf(pegasusThemeId))
  expect(root.dataset).toMatchObject({ material: 'plain', light: 'dark' })
})
