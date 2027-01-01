import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { filesError } from '../../../services/files/__tests__/FakeFilesService'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { mountFiles } from './mountFiles'

enableAutoUnmount(afterEach)

const path = '/srv/a.conf'

/** A file of root in the tree of user "deploy", for whom sudo wants the password "right". */
async function openTree(isClosed = false) {
  const mounted = await mountFiles({ [path]: 'one' })
  const { service, wrapper, kit } = mounted
  service.put(path, 'one', { lockedBy: 'root', isClosed })
  service.sudoPassword = 'right'
  await mounted.click('[name=files-refresh]')
  const write = async (text: string) => {
    kit.write(path, text)
    await flushPromises()
  }
  const answer = async (password: string) => {
    await wrapper.get('[name=files-sudo-password]').setValue(password)
    await wrapper.get('form.question').trigger('submit')
    await flushPromises()
  }
  const line = () => wrapper.get('.sudo').text()
  return { ...mounted, write, answer, line, card: () => wrapper.get('form.question') }
}

test('saving a file of root asks for the sudo password', async () => {
  const { openRow, write, click, answer, card, line, service, wrapper, kit } = await openTree()
  await openRow('a.conf')
  expect(line()).toBe('root owns this file, so saving uses sudo.')
  await write('mine')
  expect(wrapper.get('[name=save-file]').text()).toBe('Save with sudo')
  expect(wrapper.get('[name=save-file]').attributes('title')).toBe('Save with sudo (Ctrl+S)')
  await click('[name=save-file]')
  expect(card().text()).toContain('Saving a.conf uses sudo')
  expect(card().text()).toContain('sudo password of deploy')
  const field = wrapper.get('[name=files-sudo-password]').element as HTMLInputElement
  expect(document.activeElement).toBe(field)
  await answer('wrong')
  expect(card().text()).toContain('sudo refused this password. The file is as it was')
  expect([field.value, document.activeElement === field]).toEqual(['', true])
  await answer('right')
  expect(service.textOf(path)).toBe('mine')
  expect(wrapper.find('form.question').exists()).toBe(false)
  expect(line()).toBe('Saved with sudo. Its owner and permissions are the same.')
  expect(kit.focused).toBeGreaterThan(0)
  expect(useSecretEntryStore().interrupted).toBeNull()
  await write('more')
  expect(line()).toBe('root owns this file, so saving uses sudo.')
})

test('the password goes to the keyring when the box is ticked', async () => {
  const { openRow, write, click, answer, wrapper, sudo } = await openTree()
  await openRow('a.conf')
  await write('mine')
  await click('[name=save-file]')
  await wrapper.get('[name=keep-sudo-password]').setValue(true)
  await answer('right')
  expect([...sudo.passwords.values()]).toEqual(['right'])
})

test('a full keyring does not hide that the file is saved', async () => {
  const { openRow, write, click, answer, wrapper, sudo, line } = await openTree()
  sudo.error = new Error('the keyring is locked')
  await openRow('a.conf')
  await write('mine')
  await click('[name=save-file]')
  await wrapper.get('[name=keep-sudo-password]').setValue(true)
  await answer('right')
  expect(wrapper.get('[role=alert]').text()).toContain('the keyring is locked')
  expect(line()).toContain('Saved with sudo.')
})

test('an empty password asks nothing, and Escape leaves the text as it is', async () => {
  const { openRow, write, click, answer, card, service, wrapper } = await openTree()
  await openRow('a.conf')
  await write('mine')
  await click('[name=save-file]')
  const calls = service.calls.length
  await answer('')
  expect(service.calls).toHaveLength(calls)
  await card().trigger('keydown', { key: 'Escape' })
  expect(wrapper.find('form.question').exists()).toBe(false)
  expect(wrapper.find('[aria-label="Not saved"]').exists()).toBe(true)
  expect(useSecretEntryStore().interrupted).toBeNull()
})

test('a closed file has a lock and opens with sudo', async () => {
  const { openRow, row, click, answer, wrapper, kit } = await openTree(true)
  expect(row('a.conf').find('[aria-label="Closed to deploy"]').exists()).toBe(true)
  await openRow('a.conf')
  const said = wrapper.get('.trouble').text()
  expect(said).toContain('deploy cannot read a.conf')
  expect(said).toContain('root owns it and keeps it closed to other users.')
  await click('[name=trouble-openAsRoot]')
  expect(wrapper.get('form.question').text()).toContain('Opening a.conf uses sudo')
  await answer('right')
  expect(kit.shown).toBe(kit.buffers[0])
  expect(wrapper.find('.trouble').exists()).toBe(false)
})

test('a user without sudo keeps the text', async () => {
  const { openRow, write, click, wrapper, service } = await openTree()
  await openRow('a.conf')
  await write('mine')
  service.failures.saveFileAsRoot = filesError('sudo_not_allowed')
  await click('[name=save-file]')
  expect(wrapper.get('.trouble').text()).toContain('deploy may not use sudo for files here')
  expect(wrapper.findAll('.trouble button').map((button) => button.text())).toEqual([
    'Save a copy elsewhere',
    'Copy the text',
  ])
})

test('a mistake in sudoers shows its line and goes to it', async () => {
  const { openRow, write, click, wrapper, service, kit } = await openTree()
  await openRow('a.conf')
  await write('mine')
  const output = 'syntax error near line 9\n%sudo ALL=(ALL:ALL ALL'
  service.failures.saveFileAsRoot = filesError('sudoers_mistake', { line: '9', output })
  await click('[name=save-file]')
  expect(wrapper.get('.trouble h2').text()).toBe('a.conf has a mistake in line 9')
  expect(wrapper.get('.trouble pre').text()).toBe(output)
  await click('[name=trouble-goToLine]')
  expect(kit.line).toBe(9)
  service.failures.saveFileAsRoot = filesError('sudoers_mistake', { line: '', output: 'bad' })
  await click('[name=save-file]')
  expect(wrapper.get('.trouble h2').text()).toBe('a.conf has a mistake')
  expect(wrapper.find('[name=trouble-goToLine]').exists()).toBe(false)
})

test('a new file in a folder of root is created by its first save', async () => {
  const { wrapper, click, service, rows, answer, line } = await openTree()
  service.put('/srv/', '', { lockedBy: 'root' })
  await click('[name=files-newFile]')
  await wrapper.get('[role=tree] input').setValue('b.conf')
  await wrapper.get('[role=tree] input').trigger('keydown', { key: 'Enter' })
  await flushPromises()
  expect(line()).toBe('New file. root owns srv, so creating it uses sudo.')
  await click('[name=save-file]')
  await answer('right')
  expect(service.textOf('/srv/b.conf')).toBe('')
  expect(line()).toBe('Created with sudo. root owns it, as it owns srv.')
  expect(
    rows()
      .map((item) => item.text())
      .join(),
  ).toContain('b.conf')
})

test('a closed folder opens with sudo in the tree', async () => {
  const { wrapper, click, service, openRow, answer, row } = await openTree()
  service.put('/srv/private/', '', { lockedBy: 'root', isClosed: true })
  service.put('/srv/private/key.pem', 'x')
  await click('[name=files-refresh]')
  await openRow('private')
  expect(wrapper.text()).toContain('root keeps this folder closed.')
  // What is in a disabled line counts as disabled too.
  expect(wrapper.find('[aria-disabled=true] [name=unlock-folder]').exists()).toBe(false)
  await click('[name=unlock-folder]')
  expect(wrapper.get('form.question').text()).toContain('Opening private uses sudo')
  await answer('right')
  expect(wrapper.find('form.question').exists()).toBe(false)
  expect(row('key.pem').exists()).toBe(true)
})

test('a folder that sudo does not open says why', async () => {
  const { wrapper, click, service, openRow } = await openTree()
  service.put('/srv/private/', '', { lockedBy: 'root', isClosed: true })
  service.failures.listFolderAsRoot = filesError('sudo_not_allowed')
  await click('[name=files-refresh]')
  await openRow('private')
  await click('[name=unlock-folder]')
  expect(wrapper.text()).toContain('This user may not use sudo for files here.')
  expect(wrapper.find('form.question').exists()).toBe(false)
})
