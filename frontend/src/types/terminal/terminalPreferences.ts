/** The shapes the cursor of a terminal can have. */
export const cursorShapes = ['block', 'line', 'underline'] as const

/** One of `cursorShapes`. */
export type CursorShape = (typeof cursorShapes)[number]

/** How the user wants every terminal to be, besides the size of its font. */
export interface TerminalPreferences {
  cursorShape: CursorShape
  isCursorBlinking: boolean
  /** Whether what is selected goes to the clipboard without a shortcut. */
  copiesSelection: boolean
}
