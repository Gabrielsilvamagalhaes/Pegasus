import { expect, test } from 'vitest'
import { FakeHostImportService } from '../../../services/hostimport/__tests__/FakeHostImportService'
import { importableHosts } from '../../../services/hostimport/__tests__/importableFixtures'
import { useHostImport } from '../useHostImport'

test('picks at first what can be saved and reached', async () => {
  const choice = useHostImport(new FakeHostImportService(importableHosts()))
  await choice.read()
  expect([...choice.picked.value]).toEqual(['web'])
  expect(choice.allPicked.value).toBe(false)
})

test('picks all that can be saved, and none', async () => {
  const choice = useHostImport(new FakeHostImportService(importableHosts()))
  await choice.read()
  choice.toggleAll()
  expect([...choice.picked.value]).toEqual(['web', 'inner'])
  choice.toggleAll()
  expect([...choice.picked.value]).toEqual([])
})

test('saves the picked hosts alone', async () => {
  const service = new FakeHostImportService(importableHosts())
  const choice = useHostImport(service)
  await choice.read()
  choice.toggle('inner')
  choice.toggle('web')
  expect(await choice.save()).toBe(true)
  expect(service.saved.map(({ name }) => name)).toEqual(['inner'])
})

test('keeps the choice when saving fails, and reads anew after a failure', async () => {
  const service = new FakeHostImportService(importableHosts())
  const choice = useHostImport(service)
  await choice.read()
  service.error = new Error('disk full')
  expect(await choice.save()).toBe(false)
  expect(choice.failure.value?.detail).toBe('disk full')
  expect([...choice.picked.value]).toEqual(['web'])
  await choice.read()
  expect([choice.offer.value, choice.busy.value]).toEqual([null, false])
  service.error = null
  await choice.read()
  expect(choice.failure.value).toBeNull()
})
