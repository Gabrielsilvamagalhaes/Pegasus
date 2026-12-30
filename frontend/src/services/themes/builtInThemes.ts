import {
  type Theme,
  type ThemeId,
  type ThemeTones,
  terminalColorNames,
  windowColorNames,
} from '../../types/themes/theme'

/** One row of the list below, with the colors in the order of the names in theme.ts. */
function builtIn(id: ThemeId, window: string, terminal: string): Theme {
  const colors = (row: string, names: readonly string[]) =>
    Object.fromEntries(row.split(' ').map((digits, at) => [names[at], `#${digits}`]))
  return {
    id,
    name: '',
    window: colors(window, windowColorNames) as Theme['window'],
    terminal: colors(terminal, terminalColorNames) as Theme['terminal'],
  }
}

/** The same theme in both lights. They share one card: see ThemeGallery.vue. */
export const glassThemeIds = { dark: 'liquid-glass', light: 'liquid-glass-light' } as const

/** What Pegasus looks like until the user chooses. */
export const pegasusThemeId: ThemeId = 'pegasus'

/**
 * The themes that come with Pegasus. The terminal of the first has the default colors of
 * xterm.js, and the six after Pegasus Light follow the palettes of the projects they are named after.
 * Some colors of their windows are lighter or darker than there, where a text could not be
 * read: see __tests__/builtInThemes.test.ts. So are the bright ones of Solarized Light, which
 * are greys there: a terminal writes bold text, such as the folders of ls, in them.
 *
 * @example builtInThemes.map(({ id }) => t(`themes.names.${id}`))
 */
export const builtInThemes: readonly Theme[] = [
  builtIn(
    'pegasus',
    '12161f 262e3f e8ecf4 8fb6ff f2b552 ff9a91',
    '2e3436 cc0000 4e9a06 c4a000 3465a4 75507b 06989a d3d7cf ' +
      '555753 ef2929 8ae234 fce94f 729fcf ad7fa8 34e2e2 eeeeec',
  ),
  builtIn(
    'pegasus-light',
    'ffffff e6ebf4 1a2233 1f57c3 8a5200 b3261e',
    '1a2233 b3261e 2f7a34 8a6100 1f57c3 8a3a9c 0b7480 5b667c ' +
      '5b667c cf3a30 38913e a37200 3b70dc a552b8 14909e 1a2233',
  ),
  builtIn(
    'dracula',
    '282a36 383b4c f8f8f2 bd93f9 ffb86c ff8585',
    '21222c ff5555 50fa7b f1fa8c bd93f9 ff79c6 8be9fd f8f8f2 ' +
      '6272a4 ff6e6e 69ff94 ffffa5 d6acff ff92df a4ffff ffffff',
  ),
  builtIn(
    'nord',
    '2e3440 3b4252 eceff4 88c0d0 ebcb8b e59aa1',
    '3b4252 bf616a a3be8c ebcb8b 81a1c1 b48ead 88c0d0 e5e9f0 ' +
      '4c566a bf616a a3be8c ebcb8b 81a1c1 b48ead 8fbcbb eceff4',
  ),
  builtIn(
    'tokyo-night',
    '1a1b26 292e42 c0caf5 7aa2f7 e0af68 f7869a',
    '15161e f7768e 9ece6a e0af68 7aa2f7 bb9af7 7dcfff a9b1d6 ' +
      '414868 f7768e 9ece6a e0af68 7aa2f7 bb9af7 7dcfff c0caf5',
  ),
  builtIn(
    'catppuccin-mocha',
    '1e1e2e 313244 cdd6f4 89b4fa fab387 f38ba8',
    '45475a f38ba8 a6e3a1 f9e2af 89b4fa f5c2e7 94e2d5 bac2de ' +
      '585b70 f38ba8 a6e3a1 f9e2af 89b4fa f5c2e7 94e2d5 a6adc8',
  ),
  builtIn(
    'gruvbox-dark',
    '282828 3c3836 ebdbb2 8fb0a3 fabd2f fd8577',
    '282828 cc241d 98971a d79921 458588 b16286 689d6a a89984 ' +
      '928374 fb4934 b8bb26 fabd2f 83a598 d3869b 8ec07c ebdbb2',
  ),
  builtIn(
    'solarized-light',
    'fdf6e3 eee8d5 073642 1a66a0 85600a b8241f',
    '073642 dc322f 859900 b58900 268bd2 d33682 2aa198 657b83 ' +
      '586e75 cb4b16 6c7a00 946f00 1f74b0 6c71c4 1f857c 073642',
  ),
  {
    ...builtIn(
      glassThemeIds.dark,
      '101827 26324a f5f7fc 8cc4ff ffc266 ffa19a',
      '2b3650 ff7b72 5fe08a ffd84d 74b8ff d9a1ff 74dcff dfe5f2 ' +
        '8490ac ff958d 86eda8 ffe27d 9accff e5bfff 9ee7ff ffffff',
    ),
    material: 'glass',
  },
  {
    ...builtIn(
      glassThemeIds.light,
      'fbfcff e6ecf8 131a2a 0050b8 7d4400 b01c16',
      '131a2a b01c16 1d6b32 7a5200 0050b8 84309a 046873 55607a ' +
        '55607a c42a22 24773b 875b00 1660c9 9340aa 0b7480 131a2a',
    ),
    material: 'glass',
  },
]

/** The tones that were chosen by hand, in place of those that themeTones.ts works out. */
export const builtInTones: Readonly<Record<ThemeId, Partial<ThemeTones>>> = {
  // As in styles/base.css, which paints the window until a theme does.
  [pegasusThemeId]: {
    '--surface-selected': '#38435a',
    '--surface-approval': '#33291a',
    '--surface-failure': '#331d26',
    '--border': '#525f7a',
    '--field-border': '#8491ab',
    '--text-muted': '#adb7c9',
    '--text-approval': '#d3c7b2',
    '--success': '#8bd49c',
    '--code-string': '#a5d6b0',
    '--code-value': '#cbb8f2',
  },
  // Quieter text would be lost where the wallpaper shines through the glass.
  [glassThemeIds.dark]: { '--text-muted': '#ccd5e8' },
  [glassThemeIds.light]: { '--text-muted': '#434d66' },
}
