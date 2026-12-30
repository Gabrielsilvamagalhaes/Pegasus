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

/** The green and the red of a difference, as in git and whatever colors the user chose. */
const difference = {
  onDark: { added: '#8bd49c', removed: '#ff9a91' },
  onLight: { added: '#1a7f37', removed: '#cf222e' },
  /** Of the lines, as in --diff-added and --diff-removed. */
  tint: { added: '#2ea043', removed: '#f85149' },
} as const

/**
 * Whether a theme has dark text on light ground.
 *
 * @example isLightTheme(store.shown)
 */
export function isLightTheme(theme: Theme): boolean {
  return isLightColor(theme.window.surface)
}

type DifferenceTones = Pick<ThemeTones, '--diff-added-text' | '--diff-removed-text'>

/** They stand on `others`, and on the lines tinted over the surface or a dialog. */
function differenceTones(theme: Theme, others: readonly HexColor[]): DifferenceTones {
  const { added, removed } = difference[isLightTheme(theme) ? 'onLight' : 'onDark']
  const { tint } = difference
  const { surface, raised, text } = theme.window
  const tinted = (shade: HexColor) =>
    [surface, raised].map((color) => mixColors(color, shade, 0.25))
  const readable = (color: HexColor, shade: HexColor) =>
    readableColor(color, text, [surface, raised, ...others, ...tinted(shade)])
  return {
    '--diff-added-text': readable(added, tint.added),
    '--diff-removed-text': readable(removed, tint.removed),
  }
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
    ...differenceTones(theme, [selected, approval]),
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

/**
 * The colors of a usual prompt, which has the bright ones on dark ground.
 *
 * @example promptColorsOf(theme).login
 */
export function promptColorsOf(theme: Theme): Record<'login' | 'folder', HexColor> {
  const { green, blue, brightGreen, brightBlue } = theme.terminal
  const isLight = isLightTheme(theme)
  return { login: isLight ? green : brightGreen, folder: isLight ? blue : brightBlue }
}
