export const glassWallpapers = ['tide', 'dusk', 'aurora', 'graphite'] as const
/** What is drawn behind the glass. */
export type GlassWallpaper = (typeof glassWallpapers)[number]

export const glassMotions = ['off', 'calm', 'fluid'] as const
/** `calm` moves without swinging past its goal, and `fluid` swings like a drop. */
export type GlassMotion = (typeof glassMotions)[number]

/** How the user wants the glass, in every theme that is made of it. */
export interface GlassLook {
  /** From 0 for clear to 100 for tinted. */
  tint: number
  /** How much the edges bend what is behind them, from 0 to 100. */
  bend: number
  motion: GlassMotion
  wallpaper: GlassWallpaper
  /** The waves of the wallpaper go on by themselves. */
  drifts: boolean
}

/** What the computer can draw: all of it, less of it, or nothing. */
export type GlassEffort = 'full' | 'less' | 'none'
