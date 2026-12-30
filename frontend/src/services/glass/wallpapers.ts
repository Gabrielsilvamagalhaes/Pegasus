import type { GlassWallpaper } from '../../types/glass/glassLook'
import type { HexColor } from '../../types/themes/theme'
import { redGreenBlue } from '../themes/hexColor'

/** The ground, and the five waves over it from the top down. */
type WallpaperColors = readonly [HexColor, HexColor, HexColor, HexColor, HexColor, HexColor]

/** The colors of every wallpaper, on dark glass. On light glass they are mixed with white. */
export const wallpaperColors: Record<GlassWallpaper, WallpaperColors> = {
  tide: ['#0a1a58', '#123fb4', '#1f8fd6', '#6a4be0', '#d35a9c', '#14286f'],
  dusk: ['#2a1147', '#7a2a86', '#d14f6e', '#f08a4b', '#5b2fa8', '#1d1550'],
  aurora: ['#04302f', '#0b6b62', '#25b08a', '#2f7fd0', '#6a58d6', '#06263f'],
  graphite: ['#16181d', '#2b303a', '#4c5566', '#6f7b90', '#39414f', '#1b1f27'],
}

/**
 * The colors of a wallpaper as the shader takes them, three numbers for each.
 *
 * @example gl.uniform3fv(place, wallpaperNumbers('tide'))
 */
export function wallpaperNumbers(wallpaper: GlassWallpaper): number[] {
  return wallpaperColors[wallpaper].flatMap(redGreenBlue)
}

/**
 * Sets --wall-0 to --wall-5, from which styles/glass.css draws a plainer wallpaper.
 *
 * @example paintWallpaper(document.documentElement, 'dusk')
 */
export function paintWallpaper(root: HTMLElement, wallpaper: GlassWallpaper): void {
  wallpaperColors[wallpaper].forEach((color, at) => {
    root.style.setProperty(`--wall-${at}`, color)
  })
}
