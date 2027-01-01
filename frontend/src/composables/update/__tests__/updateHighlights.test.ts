import { expect, test } from 'vitest'
import { versionNews } from '../../../services/update/__tests__/FakeUpdateService'
import { highlightsOf } from '../updateHighlights'

test('what is new in any version comes before what is improved or fixed in the newest', () => {
  const { changes, more } = highlightsOf([
    versionNews('0.3.0', 'fixed: A', 'improved: B', 'new: C'),
    versionNews('0.2.0', 'new: D', 'improved: E'),
  ])
  expect(changes.map(({ title }) => title)).toEqual(['C', 'D', 'B'])
  expect(more).toBe(2)
})

test('a small update is told whole', () => {
  expect(highlightsOf([versionNews('0.3.1', 'fixed: A')])).toEqual({
    changes: [{ kind: 'fixed', title: 'A' }],
    more: 0,
  })
})
