import { expect, test } from 'vitest'
import { builtInThemes, glassThemeIds } from '../builtInThemes'
import { isOfGlassPair, withOneGlass } from '../glassPair'

test.each([
  ['nord', glassThemeIds.dark],
  [glassThemeIds.dark, glassThemeIds.dark],
  [glassThemeIds.light, glassThemeIds.light],
])('with %s chosen the card is of %s', (chosen, shown) => {
  const cards = withOneGlass(builtInThemes, chosen)
  expect(cards).toHaveLength(builtInThemes.length - 1)
  expect(cards.filter(({ id }) => isOfGlassPair(id)).map(({ id }) => id)).toEqual([shown])
})
