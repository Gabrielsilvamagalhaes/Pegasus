import { expect, test } from 'vitest'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import type { HostDetails, HostId } from '../../../types/hosts/host'
import { useHostForm, useHostFormSection } from '../useHostForm'

function recordingSave() {
  const saves: { id: HostId | null; details: HostDetails }[] = []
  const save = async (id: HostId | null, details: HostDetails) => {
    saves.push({ id, details })
    return { ...details, id: id ?? 'new' }
  }
  return { saves, save }
}

test('starts with port 22 and reads tags and a blank port', async () => {
  const { saves, save } = recordingSave()
  const form = useHostForm(null, save)
  expect(form.fields.port).toBe('22')
  Object.assign(form.fields, { name: 'a', port: ' ', tags: ' prod, , db ' })
  expect(await form.submit()).toBe(true)
  expect(saves[0]?.details).toMatchObject({ port: 22, tags: ['prod', 'db'] })
})

test.each(['abc', '22.5', '-1', '123456'])('rejects port %s before saving', async (port) => {
  const { saves, save } = recordingSave()
  const form = useHostForm(null, save)
  form.fields.port = port
  expect(await form.submit()).toBe(false)
  expect(form.failure.value?.code).toBe('hosts.invalid_port')
  expect(form.failure.value?.params).toEqual({ value: port })
  expect(saves).toEqual([])
})

test('a failing section keeps the host, so the retry updates it', async () => {
  const { saves, save } = recordingSave()
  const form = useHostForm(null, save)
  let failing = true
  form.section.onSaved(async () => {
    if (failing) throw new Error('keyring locked')
  })
  expect(await form.submit()).toBe(false)
  expect(form.failure.value?.detail).toBe('keyring locked')
  failing = false
  expect(await form.submit()).toBe(true)
  expect(saves.map((entry) => entry.id)).toEqual([null, 'new'])
})

test('editing starts from the saved host', () => {
  const [host] = savedHosts()
  if (!host) throw new Error('fixture is empty')
  const form = useHostForm(host, recordingSave().save)
  expect(form.fields).toEqual({
    name: 'db-1',
    address: '10.0.0.1',
    port: '22',
    user: 'root',
    tags: 'prod, db',
  })
})

test('a section outside the form is told where it belongs', () => {
  expect(() => useHostFormSection()).toThrow('expected a section listed in hostFormSections')
})

test('a section that refuses keeps the host from being saved', async () => {
  const { saves, save } = recordingSave()
  const form = useHostForm(null, save)
  const detail = 'invalid key path: id; expected /absolute or ~/path'
  let refusing = true
  form.section.beforeSave(() => {
    if (!refusing) return
    throw new Error(detail, {
      cause: { code: 'keyauth.path_relative', detail, params: { value: 'id' } },
    })
  })
  expect(await form.submit()).toBe(false)
  expect(form.failure.value?.code).toBe('keyauth.path_relative')
  expect(saves).toEqual([])
  expect(form.saved.value).toBeNull()
  refusing = false
  expect(await form.submit()).toBe(true)
  expect(saves).toHaveLength(1)
})
