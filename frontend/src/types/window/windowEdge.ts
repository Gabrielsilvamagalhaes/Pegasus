import type { HexColor } from '../themes/theme'

/** How the window ends on the desktop. */
export interface WindowEdge {
  /** Of the corners in pixels, while the window is not maximized. */
  radius: number
  /** The color of the line along the edge, with its opacity in the last two of eight digits. */
  line: HexColor
}
