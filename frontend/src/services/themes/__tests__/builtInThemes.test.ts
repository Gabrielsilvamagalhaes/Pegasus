import { describe, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import baseStyles from '../../../styles/base.css?raw'
import {
  type HexColor,
  terminalColorNames,
  themeVariables,
  windowColorNames,
} from '../../../types/themes/theme'
import { builtInThemes, pegasusThemeId } from '../builtInThemes'
import { contrastOf, hexColorOf, lowestContrast, mixColors } from '../hexColor'
import { isLightTheme, tonesOf, xtermColorsOf } from '../themeTones'

test('Pegasus looks as the styles say before a theme is painted', () => {
  const pegasus = builtInThemes.find(({ id }) => id === pegasusThemeId)
  if (!pegasus) throw new Error('no theme pegasus; expected it first')
  const tones = tonesOf(pegasus)
  const inStyles = themeVariables.map((name) => [
    name,
    baseStyles.match(new RegExp(`${name}: (#[0-9a-f]{6});`))?.[1],
  ])
  expect(tones).toEqual(Object.fromEntries(inStyles))
})

test('three of them are light', () => {
  expect(builtInThemes.filter(isLightTheme).map(({ id }) => id)).toEqual([
    'pegasus-light',
    'solarized-light',
    'liquid-glass-light',
  ])
})

test.each(builtInThemes.filter(isLightTheme).map((theme) => [theme.id, theme] as const))(
  'no color of a terminal is lost on the light ground of %s',
  (_, { terminal, window }) => {
    const contrasts = terminalColorNames.map((name) => contrastOf(terminal[name], window.surface))
    expect(Math.min(...contrasts)).toBeGreaterThan(2.8)
  },
)

describe.each(builtInThemes.map((theme) => [theme.id, theme] as const))('%s', (id, theme) => {
  const tones = tonesOf(theme)
  const { surface, raised } = theme.window

  test('has a name and every color', () => {
    expect(createTranslations().global.te(`themes.names.${id}`)).toBe(true)
    for (const name of windowColorNames) expect(hexColorOf(theme.window[name])).not.toBeNull()
    for (const name of terminalColorNames) expect(hexColorOf(theme.terminal[name])).not.toBeNull()
  })

  test.each([
    '--text',
    '--text-muted',
    '--you',
    '--agent',
    '--danger',
    '--measure',
    '--success',
  ] as const)('%s can be read on both grounds', (name) => {
    expect(lowestContrast(tones[name], [surface, raised])).toBeGreaterThanOrEqual(4.5)
  })

  test('the other texts can be read where they stand', () => {
    const { you, agent, danger, text } = theme.window
    const readable = [
      lowestContrast(text, [tones['--surface-selected']]),
      lowestContrast(tones['--text-muted'], [tones['--surface-selected']]),
      lowestContrast(tones['--text-approval'], [tones['--surface-approval']]),
      lowestContrast(text, [tones['--surface-failure']]),
      lowestContrast(tones['--text-on-color'], [you, agent, danger]),
      lowestContrast(tones['--code-string'], [surface]),
      lowestContrast(tones['--code-value'], [surface]),
    ]
    expect(Math.min(...readable)).toBeGreaterThanOrEqual(4.5)
  })

  test('a difference can be read, on its green and red lines too', () => {
    const lines = (tint: HexColor) => [surface, raised].map((color) => mixColors(color, tint, 0.25))
    const [green, red] = [lines('#2ea043'), lines('#f85149')]
    const count = [surface, tones['--surface-selected'], tones['--surface-approval']]
    const readable = [
      lowestContrast(theme.window.text, [...green, ...red]),
      lowestContrast(tones['--diff-added-text'], [...green, ...count]),
      lowestContrast(tones['--diff-removed-text'], [...red, ...count]),
    ]
    expect(Math.min(...readable)).toBeGreaterThanOrEqual(4.5)
  })

  test('a field is told from what is around it', () => {
    expect(lowestContrast(tones['--field-border'], [surface, raised])).toBeGreaterThanOrEqual(3)
  })

  test('its terminal lets through what is drawn behind the text', () => {
    expect(xtermColorsOf(theme)).toMatchObject({
      background: `${surface}00`,
      foreground: theme.window.text,
      red: theme.terminal.red,
    })
  })
})
