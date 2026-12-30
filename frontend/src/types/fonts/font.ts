/** The fonts to choose from, all of them free (SIL Open Font License) and part of the app. */
export const fontFamilies = [
  'JetBrains Mono',
  'Fira Code',
  'Cascadia Code',
  'IBM Plex Mono',
  'Source Code Pro',
] as const

/** One of `fontFamilies`. */
export type FontFamily = (typeof fontFamilies)[number]

/** The font of the terminal, files and commands. */
export interface ChosenFont {
  family: FontFamily
  /** Whether menus, buttons and messages have it too, in place of the font of Pegasus. */
  isInWholeWindow: boolean
}
