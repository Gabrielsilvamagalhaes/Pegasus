/** A color as six hexadecimal digits, such as `#12161f`. */
export type HexColor = `#${string}`

/** What the user picks for the window. Every other tone of it follows from these. */
export const windowColorNames = ['surface', 'raised', 'text', 'you', 'agent', 'danger'] as const

/** One of `windowColorNames`. */
export type WindowColorName = (typeof windowColorNames)[number]

/** The colors that programs in a terminal ask for, in the order of their numbers. */
export const terminalColorNames = [
  'black',
  'red',
  'green',
  'yellow',
  'blue',
  'magenta',
  'cyan',
  'white',
  'brightBlack',
  'brightRed',
  'brightGreen',
  'brightYellow',
  'brightBlue',
  'brightMagenta',
  'brightCyan',
  'brightWhite',
] as const

/** One of `terminalColorNames`. */
export type TerminalColorName = (typeof terminalColorNames)[number]

export type ThemeId = string

/** What the panes of the window are made of. Without one they are plain color. */
export type ThemeMaterial = 'glass'

/** The colors of the whole window and of what runs in its terminals. */
export interface Theme {
  id: ThemeId
  /** What the user called it. Empty for one that comes with Pegasus. */
  name: string
  window: Record<WindowColorName, HexColor>
  terminal: Record<TerminalColorName, HexColor>
  material?: ThemeMaterial
}

/** The variables of styles/base.css that a theme sets. */
export const themeVariables = [
  '--surface',
  '--surface-raised',
  '--surface-selected',
  '--surface-approval',
  '--surface-failure',
  '--border',
  '--field-border',
  '--text',
  '--text-muted',
  '--text-approval',
  '--you',
  '--agent',
  '--danger',
  '--measure',
  '--success',
  '--diff-added-text',
  '--diff-removed-text',
  '--text-on-color',
  '--code-string',
  '--code-value',
] as const

/** A color for each of `themeVariables`. */
export type ThemeTones = Record<(typeof themeVariables)[number], HexColor>
