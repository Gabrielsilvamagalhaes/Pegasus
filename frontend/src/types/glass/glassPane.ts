/**
 * What a pane of glass is for: a `cap` holds a button or a few, `side` and `content` are
 * parts of the window, and `over` floats above the text of others.
 */
export type GlassPaneKind = 'cap' | 'side' | 'content' | 'over'

/** Pixels of the window, from its upper left corner. */
export interface GlassRect {
  x: number
  y: number
  width: number
  height: number
}

/** One pane, as it is drawn. */
export interface GlassPane {
  rect: GlassRect
  kind: GlassPaneKind
  /** Red, for what stops something. */
  isDanger: boolean
}

/** What all panes of one drawing share. */
export interface GlassScene {
  width: number
  height: number
  /** Seconds that the wallpaper has moved. */
  time: number
  isLight: boolean
  /** From 0 for clear glass to 1 for the most tinted. */
  tint: number
  /** How much the edges bend, 1 being as much as real glass seems to. */
  bend: number
  /** The colors of the wallpaper: see wallpaperNumbers. */
  waves: readonly number[]
  /** The ground of the terminal in the theme, as red, green and blue from 0 to 1. */
  ground: readonly [number, number, number]
  /** Where the light of the pointer is, and how strong from 0 to 1. */
  pointer: readonly [number, number, number]
  /** Where the last click was, and the seconds since. */
  ripple: readonly [number, number, number]
}
