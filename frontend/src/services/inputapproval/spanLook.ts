import type { ScreenColor, ScreenSpan } from '../../types/inputapproval/screenToApprove'
import { type HexColor, type Theme, terminalColorNames } from '../../types/themes/theme'
import { hexColorOf, isLightColor, readableColor } from '../themes/hexColor'

/** How a stretch of a screen is drawn. Without a ground it has that of the screen. */
export interface SpanLook {
  ink: HexColor
  ground: HexColor | null
}

function themeColorOf(color: ScreenColor, theme: Theme): HexColor | null {
  const name = /^\d{1,2}$/.test(color) ? terminalColorNames[Number(color)] : undefined
  return name ? theme.terminal[name] : hexColorOf(color)
}

/**
 * The colors of a stretch of a screen in this theme. The agent reads the text whatever its
 * color, so one that would not be seen gets a shade that is (issue #35).
 *
 * @example spanLookOf(span, theme).ink
 */
export function spanLookOf(span: ScreenSpan, theme: Theme): SpanLook {
  const { surface, text } = theme.window
  const foreground = themeColorOf(span.foreground, theme) ?? text
  const background = themeColorOf(span.background, theme)
  // The cursor turns the two around as well, so it is seen on a marked line too.
  const isSwapped = span.isReversed !== span.isCursor
  const ground = isSwapped ? foreground : background
  const wanted = isSwapped ? (background ?? surface) : foreground
  const under = ground ?? surface
  return {
    ink: readableColor(wanted, isLightColor(under) ? '#000000' : '#ffffff', [under]),
    ground,
  }
}
