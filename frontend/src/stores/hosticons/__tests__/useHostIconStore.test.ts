import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeHostIconService } from '../../../services/hosticons/__tests__/FakeHostIconService'
import { automaticIcon, type HostIcon } from '../../../types/hosticons/hostIcon'
import { useHostIconStore } from '../useHostIconStore'

const globe: HostIcon = { ...automaticIcon, kind: 'symbol', name: 'globe', tint: 'teal' }

beforeEach(() => setActivePinia(createPinia()))

test('a host is automatic until its icon is read', async () => {
  const store = useHostIconStore()
  const service = new FakeHostIconService()
  service.say('a', 'ubuntu')
  expect(store.iconOf('a')).toEqual({ icon: automaticIcon, system: '' })
  await store.load(service)
  expect(store.iconOf('a')).toMatchObject({ icon: automaticIcon, system: 'ubuntu' })
  expect(store.iconOf(null)).toEqual({ icon: automaticIcon, system: '' })
})

test('saving shows the new icon', async () => {
  const store = useHostIconStore()
  await store.save(new FakeHostIconService(), 'a', globe)
  expect(store.iconOf('a').icon).toEqual(globe)
})

test('a failure keeps the icons known, and refuses a save', async () => {
  const store = useHostIconStore()
  const service = new FakeHostIconService()
  await store.save(service, 'a', globe)
  service.error = new Error('disk')
  await store.load(service)
  expect(store.iconOf('a').icon).toEqual(globe)
  await expect(store.save(service, 'a', automaticIcon)).rejects.toThrow('disk')
})
