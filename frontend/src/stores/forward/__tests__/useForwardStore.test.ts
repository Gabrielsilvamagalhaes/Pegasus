import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeForwardService } from '../../../services/forward/__tests__/FakeForwardService'
import { useForwardStore } from '../useForwardStore'

beforeEach(() => setActivePinia(createPinia()))

test('reads what runs, follows changes and drops the stopped', async () => {
  const service = new FakeForwardService()
  service.running = [{ forwardId: 'a', state: 'active', code: '', params: {} }]
  const store = useForwardStore()
  await store.follow(service)
  await store.follow(service)
  expect(store.statuses.a?.state).toBe('active')
  await service.start('b')
  await service.stop('a')
  expect(Object.keys(store.statuses)).toEqual(['b'])
})

test('a change heard during the snapshot wins over it', async () => {
  const service = new FakeForwardService()
  service.running = [{ forwardId: 'a', state: 'active', code: '', params: {} }]
  const following = useForwardStore().follow(service)
  await service.stop('a')
  await following
  expect(useForwardStore().statuses.a).toBeUndefined()
})
