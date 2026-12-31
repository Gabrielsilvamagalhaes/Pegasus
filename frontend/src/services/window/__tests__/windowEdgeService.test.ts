import { expect, test } from 'vitest'
import type { WindowEdge } from '../../../types/window/windowEdge'
import { builtInThemes } from '../../themes/builtInThemes'
import { windowEdgeOf } from '../windowEdgeOf'
import { createWailsWindowEdgeService, type WindowEdgeBindings } from '../windowEdgeService'

class FakeWindowEdgeBindings implements WindowEdgeBindings {
  readonly given: WindowEdge[] = []

  async SetEdge(edge: WindowEdge): Promise<void> {
    this.given.push(edge)
  }
}

test('hands the edge to the backend', async () => {
  const bindings = new FakeWindowEdgeBindings()
  await createWailsWindowEdgeService(bindings).setEdge({ radius: 18, line: '#414b61ff' })
  expect(bindings.given).toEqual([{ radius: 18, line: '#414b61ff' }])
})

test('every theme has round corners and a line the backend takes', () => {
  for (const theme of builtInThemes) {
    for (const isNarrow of [false, true]) {
      const { radius, line } = windowEdgeOf(theme, isNarrow)
      expect(radius).toBeGreaterThanOrEqual(12)
      expect(line).toMatch(/^#[0-9a-f]{8}$/)
    }
  }
})
