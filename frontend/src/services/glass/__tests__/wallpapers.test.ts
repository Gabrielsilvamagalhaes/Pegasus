import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { glassWallpapers } from '../../../types/glass/glassLook'
import { paintWallpaper, wallpaperNumbers } from '../wallpapers'

test.each(glassWallpapers)('%s has a name and six colors for the shader', (wallpaper) => {
  expect(createTranslations().global.te(`themes.look.wallpapers.${wallpaper}`)).toBe(true)
  const numbers = wallpaperNumbers(wallpaper)
  expect(numbers).toHaveLength(18)
  expect(numbers.every((part) => part >= 0 && part <= 1)).toBe(true)
})

test('tells the styles its colors', () => {
  const root = document.createElement('div')
  paintWallpaper(root, 'aurora')
  expect(root.style.getPropertyValue('--wall-0')).toBe('#04302f')
  expect(root.style.getPropertyValue('--wall-5')).toBe('#06263f')
})
