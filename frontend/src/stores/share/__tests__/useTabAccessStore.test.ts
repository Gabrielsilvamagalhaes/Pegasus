import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { useTabAccessStore } from '../useTabAccessStore'

beforeEach(() => setActivePinia(createPinia()))

test('offers nothing for a tab before the backend told of it', async () => {
  const store = useTabAccessStore()
  expect(store.accessOf('mine')).toBe('out_of_reach')
  await store.read(new FakeShareService({ mine: 'private' }), 'mine')
  expect(store.accessOf('mine')).toBe('private')
  expect(store.accessOf('other')).toBe('out_of_reach')
})

test('what the user chose is not undone by an answer that was on its way', async () => {
  const store = useTabAccessStore()
  const service = new FakeShareService()
  let release = () => {}
  service.answering = new Promise((resolve) => {
    release = resolve
  })
  const reading = store.read(service, 'mine')
  await store.setPrivate(service, 'mine', true)
  release()
  await reading
  expect(store.accessOf('mine')).toBe('private')
})

test('a choice that failed changes nothing', async () => {
  const store = useTabAccessStore()
  const service = new FakeShareService()
  await store.read(service, 'mine')
  service.error = new Error('gone')
  await expect(store.setPrivate(service, 'mine', true)).rejects.toThrow('gone')
  expect(store.accessOf('mine')).toBe('open')
})
