import type { Theme } from '../../types/themes/theme'
import type { WindowEdge } from '../../types/window/windowEdge'
import { mixColors } from '../themes/hexColor'
import { isLightTheme, tonesOf } from '../themes/themeTones'

/** The radius of a pane of glass and what is between it and the edge: see glass.css. */
const glassRadius = { wide: 22 + 10, narrow: 22 + 8 }

/** The same of `.main` in WindowShell.vue, which reaches the edge of a narrow window. */
const plainRadius = { wide: 10 + 8, narrow: 12 }

/**
 * The edge that goes with a theme. The corners follow those of the panes, so that what is
 * between the two is as wide there as along the sides.
 *
 * @example windowEdgeOf(store.shown, false) // { radius: 18, line: '#414b61ff' }
 */
export function windowEdgeOf(theme: Theme, isNarrow: boolean): WindowEdge {
  const width = isNarrow ? 'narrow' : 'wide'
  if (theme.material === 'glass') {
    return { radius: glassRadius[width], line: isLightTheme(theme) ? '#14285a2e' : '#ffffff29' }
  }
  const line = mixColors(theme.window.raised, tonesOf(theme)['--border'], 0.6)
  return { radius: plainRadius[width], line: `${line}ff` }
}
