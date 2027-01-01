import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeLastConnectionService } from '../../../services/hostcards/__tests__/FakeLastConnectionService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { useLastConnectionStore } from '../useLastConnectionStore'

beforeEach(() => setActivePinia(createPinia()))

test('the last one used comes first, and those never used keep their order', async () => {
  const service = new FakeLastConnectionService()
  const store = useLastConnectionStore()
  const [first, second] = savedHosts()
  if (!first || !second) throw new Error('fixture needs two hosts')
  const third = { ...first, id: 'c', name: 'z-1' }
  const order = () => store.latestFirst([first, second, third]).map(({ id }) => id)
  expect(order()).toEqual(['a', 'b', 'c'])
  service.note('b', 5)
  service.note('c', 9)
  await store.load(service)
  expect(order()).toEqual(['c', 'b', 'a'])
  expect([store.lastOf('c'), store.lastOf('a')]).toEqual([9, null])
})

test('a failure keeps what is known', async () => {
  const service = new FakeLastConnectionService()
  const store = useLastConnectionStore()
  service.note('a', 5)
  await store.load(service)
  service.error = new Error('disk full')
  await store.load(service)
  expect(store.lastOf('a')).toBe(5)
})
