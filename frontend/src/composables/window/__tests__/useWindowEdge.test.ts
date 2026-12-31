import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { nextTick } from 'vue'
import { FakeThemeStorage } from '../../../services/themes/__tests__/FakeThemeStorage'
import { FakeWindowEdgeService } from '../../../services/window/__tests__/FakeWindowEdgeService'
import { useThemeStore } from '../../../stores/themes/useThemeStore'
import { type NarrowQuery, useWindowEdge } from '../useWindowEdge'

class FakeNarrowQuery implements NarrowQuery {
  matches = false
  private listeners: (() => void)[] = []

  addEventListener(_type: 'change', listener: () => void): void {
    this.listeners.push(listener)
  }

  become(matches: boolean): void {
    this.matches = matches
    for (const listener of this.listeners) listener()
  }
}

beforeEach(() => setActivePinia(createPinia()))

test('the edge follows the theme and the width of the window', async () => {
  const [service, narrow, store] = [
    new FakeWindowEdgeService(),
    new FakeNarrowQuery(),
    useThemeStore(),
  ]
  const edge = useWindowEdge(service, narrow)
  expect(service.edges.map(({ radius }) => radius)).toEqual([18])

  store.choose(new FakeThemeStorage(), 'liquid-glass')
  await nextTick()
  expect(service.edges.at(-1)).toEqual({ radius: 32, line: '#ffffff29' })

  narrow.become(true)
  await nextTick()
  expect(service.edges.at(-1)?.radius).toBe(30)

  store.choose(new FakeThemeStorage(), 'pegasus')
  await nextTick()
  expect(service.edges.at(-1)?.radius).toBe(12)
  edge.stop()
})

test('a window that keeps its square corners still works', async () => {
  const service = new FakeWindowEdgeService()
  service.failure = new Error('no window')
  const edge = useWindowEdge(service, new FakeNarrowQuery())
  await nextTick()
  expect(service.edges).toHaveLength(1)
  edge.stop()
})
