import { expect, test } from 'vitest'
import type { ForwardDetails, ForwardId } from '../../../types/forward/forward'
import { useForwardForm } from '../useForwardForm'

function recordedForm() {
  const saves: [ForwardId | null, ForwardDetails][] = []
  const form = useForwardForm(async (id, details) => {
    saves.push([id, details])
  })
  return { saves, form }
}

test.each([
  ['label', { label: ' ' }, ''],
  ['local_port', { localPort: '0' }, '0'],
  ['local_port', { localPort: '8o' }, '8o'],
  ['remote_host', { remoteHost: '' }, ''],
  ['remote_port', { remotePort: '65536' }, '65536'],
])('refuses an invalid %s, naming what was typed', async (field, typed, value) => {
  const { saves, form } = recordedForm()
  Object.assign(form.fields, { label: 'db', localPort: '1', remotePort: '2', ...typed })
  await form.submit()
  expect(form.failure.value?.code).toBe(`forward.invalid_${field}`)
  expect(form.failure.value?.params).toEqual({ value })
  expect(saves).toEqual([])
})

test('saves numbers, edits an existing forward and empties itself', async () => {
  const { saves, form } = recordedForm()
  const details = { label: 'db', localPort: 1, remoteHost: 'db', remotePort: 2 }
  form.edit({ ...details, id: 'f', hostId: 'h' })
  await form.submit()
  expect(saves).toEqual([['f', details]])
  expect(form.editing.value).toBeNull()
  expect(form.fields.label).toBe('')
  form.fields.label = 'x'
  form.reset()
  expect(form.fields.label).toBe('')
})
