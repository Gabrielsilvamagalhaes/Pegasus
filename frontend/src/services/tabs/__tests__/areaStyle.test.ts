import { expect, test } from 'vitest'
import { areaStyle } from '../areaStyle'

test('leaves the bar of the session out of the height', () => {
  expect(areaStyle({ left: 1 / 3, top: 0.5, width: 2 / 3, height: 0.5 })).toEqual({
    left: '33.333%',
    top: 'calc((100% - var(--session-bar)) * 0.5)',
    width: '66.667%',
    height: 'calc((100% - var(--session-bar)) * 0.5)',
  })
})
