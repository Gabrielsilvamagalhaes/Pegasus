import { expect, test } from 'vitest'
import type { ScreenSpan } from '../../../types/inputapproval/screenToApprove'
import type { Theme } from '../../../types/themes/theme'
import { builtInThemes } from '../../themes/builtInThemes'
import { contrastOf, readableContrast } from '../../themes/hexColor'
import { spanLookOf } from '../spanLook'
import { screenSpan } from './screenSamples'

const theme = builtInThemes[0] as Theme
const { surface, text } = theme.window

test.each<[string, Partial<ScreenSpan>, string, string | null]>([
  ['plain text', {}, text, null],
  ['a color of the theme', { foreground: '10' }, theme.terminal.brightGreen, null],
  ['a color of its own', { foreground: '#ffffff', background: '#000000' }, '#ffffff', '#000000'],
  ['reverse video', { isReversed: true }, surface, text],
  ['the cursor', { isCursor: true }, surface, text],
  ['the cursor on a marked line', { isReversed: true, isCursor: true }, text, null],
  ['a color that is none', { foreground: '99', background: 'red' }, text, null],
])('draws %s', (_, over, ink, ground) => {
  expect(spanLookOf(screenSpan('x', over), theme)).toEqual({ ink, ground })
})

test.each(builtInThemes)('shows text that a program hides in its ground: $id', (each) => {
  for (const color of ['0', '4', '7', '15', '#808080']) {
    const look = spanLookOf(screenSpan('x', { foreground: color, background: color }), each)
    expect(contrastOf(look.ink, look.ground ?? '#000000'), color).toBeGreaterThanOrEqual(
      readableContrast,
    )
  }
})
