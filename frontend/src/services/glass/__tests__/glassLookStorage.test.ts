import { beforeEach, expect, test } from 'vitest'
import type { GlassLook } from '../../../types/glass/glassLook'
import { createLocalGlassLookStorage, defaultGlassLook } from '../glassLookStorage'

beforeEach(() => localStorage.clear())

test('gives back what it saved', () => {
  const look: GlassLook = { tint: 0, bend: 100, motion: 'off', wallpaper: 'dusk', drifts: false }
  createLocalGlassLookStorage(localStorage).save(look)
  expect(createLocalGlassLookStorage(localStorage).load()).toEqual(look)
})

test.each([
  ['nothing', '{}'],
  ['no JSON', 'glass'],
  ['values that are none', '{"tint":101,"bend":"60","motion":"wild","wallpaper":7,"drifts":"no"}'],
])('the default stands in for %s', (_, saved) => {
  localStorage.setItem('pegasus.glass', saved)
  expect(createLocalGlassLookStorage(localStorage).load()).toEqual(defaultGlassLook)
})
