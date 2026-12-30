import { expect, test } from 'vitest'
import fontStyles from '../../../styles/fonts.css?raw'
import { fontFamilies } from '../../../types/fonts/font'

// 700 is the bold of a terminal, and 600 that of the window.
test('every font to choose from is part of the app', () => {
  const files = fontFamilies.flatMap((family) =>
    [400, 600, 700].map((weight) => `${family.toLowerCase().replaceAll(' ', '-')}/${weight}.css`),
  )
  expect(files.filter((file) => !fontStyles.includes(`@fontsource/${file}`))).toEqual([])
})
