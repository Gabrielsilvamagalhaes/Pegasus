import { expect, test } from 'vitest'
import { placeOptions } from '../placeOptions'

const window = { width: 1000, height: 600 }
const list = { width: 200, height: 180 }

test.each([
  ['under the field', { left: 40, top: 100, bottom: 136 }, list, { left: 40, top: 142 }],
  ['over it near the bottom', { left: 40, top: 500, bottom: 536 }, list, { left: 40, top: 314 }],
  ['inside the right edge', { left: 900, top: 100, bottom: 136 }, list, { left: 792, top: 142 }],
])('stands %s', (_, field, size, place) => {
  expect(placeOptions({ field, list: size, window })).toMatchObject(place)
})

test('is as high as the larger room when it fits neither way', () => {
  const tall = { width: 200, height: 900 }
  const high = placeOptions({ field: { left: 0, top: 200, bottom: 236 }, list: tall, window })
  expect(high).toEqual({ left: 8, top: 242, maxHeight: 350 })
  const low = placeOptions({ field: { left: 0, top: 400, bottom: 436 }, list: tall, window })
  expect(low).toEqual({ left: 8, top: 8, maxHeight: 386 })
})
