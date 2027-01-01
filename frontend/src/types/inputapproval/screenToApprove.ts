/** The color of the terminal when empty, a number from 0 to 15 of the theme, or a hex color. */
export type ScreenColor = string

/** A stretch of a row that looks the same all over: termscreen.Span in Go. */
export interface ScreenSpan {
  text: string
  foreground: ScreenColor
  background: ScreenColor
  isBold: boolean
  isFaint: boolean
  isItalic: boolean
  isUnderlined: boolean
  /** Swaps the two colors. */
  isReversed: boolean
  /** Whether the cursor is at it. */
  isCursor: boolean
}

/** The whole screen of a program that an input is for: ScreenToApprove in Go. */
export interface ScreenToApprove {
  columns: number
  rows: ScreenSpan[][]
  /** They count from 1, and are 0 while the program hides the cursor. */
  cursorRow: number
  cursorColumn: number
  /** The text of the row that the cursor is in. */
  cursorText: string
  /** What the program highlights, from the top. */
  marked: string[]
  /** Whether the program draws by itself. The approval is then for the cursor and the marks. */
  isLive: boolean
  /** Changes when one of those does. */
  version: number
}
