import type { ITheme } from '@xterm/xterm'
import type { HexColor, Theme, ThemeTones } from '../../types/themes/theme'
import { builtInTones } from './builtInThemes'
import {
  isLightColor,
  lowestContrast,
  mixColors,
  readableColor,
  readableContrast,
} from './hexColor'

/** The teal of what a server uses, before it is made readable on the theme. */
const measure: HexColor = '#7fd0c4'

/**
 * Whether a theme has dark text on light ground.
 *
 * @example isLightTheme(store.shown)
 */
export function isLightTheme(theme: Theme): boolean {
  return isLightColor(theme.window.surface)
}

/** The text on a button or a badge that is filled with one of the three colors. */
function textOnColor({ surface, text, you, agent, danger }: Theme['window']): HexColor {
  const filled = [you, agent, danger]
  const candidates: HexColor[] = [surface, text, '#000000', '#ffffff']
  const readable = candidates.find((color) => lowestContrast(color, filled) >= readableContrast)
  if (readable) return readable
  return candidates.reduce((best, color) =>
    lowestContrast(color, filled) > lowestContrast(best, filled) ? color : best,
  )
}

/**
 * Every tone of the window that a theme gives, most of them worked out from the few colors
 * it names, so that a text can be read whatever the user chose.
 *
 * @example tonesOf(theme)['--border']
 */
export function tonesOf(theme: Theme): ThemeTones {
  const { surface, raised, text, you, agent, danger } = theme.window
  const both = [surface, raised]
  const selected = mixColors(raised, text, 0.1)
  const approval = mixColors(surface, agent, 0.13)
  const onSurface = (color: HexColor) => readableColor(color, text, [surface])
  return {
    '--surface': surface,
    '--surface-raised': raised,
    '--surface-selected': selected,
    '--surface-approval': approval,
    '--surface-failure': mixColors(surface, danger, 0.13),
    '--border': mixColors(raised, text, 0.26),
    '--field-border': readableColor(mixColors(raised, text, 0.3), text, both, 3.1),
    '--text': text,
    '--text-muted': readableColor(mixColors(raised, text, 0.5), text, [...both, selected], 4.6),
    '--text-approval': readableColor(mixColors(text, agent, 0.25), text, [approval]),
    '--you': you,
    '--agent': agent,
    '--danger': danger,
    '--measure': readableColor(measure, text, both),
    '--success': readableColor(theme.terminal.green, text, both),
    '--text-on-color': textOnColor(theme.window),
    '--code-string': onSurface(theme.terminal.green),
    '--code-value': onSurface(theme.terminal.magenta),
    ...builtInTones[theme.id],
  }
}

/**
 * The colors of a terminal. Its ground is see-through, for what is drawn behind the text:
 * see blocks/commandBlocks.css.
 *
 * @example terminal.options.theme = xtermColorsOf(theme)
 */
export function xtermColorsOf(theme: Theme): ITheme {
  return {
    ...theme.terminal,
    background: `${theme.window.surface}00`,
    foreground: theme.window.text,
    cursor: theme.window.you,
    cursorAccent: theme.window.surface,
    selectionBackground: `${tonesOf(theme)['--border']}99`,
  }
}
