import { getActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import { mountHosts } from '../../hosts/__tests__/mountHosts'

const password = '[name=saved-password]'

test('saves the password of a new host under its ID', async () => {
  const { credentials, wrapper, click, submit } = await mountHosts()
  await click('[name=add-host]')
  await wrapper.get('[name=host-name]').setValue('cache')
  await wrapper.get(password).setValue('s3cret')
  await submit('.editor form')
  expect([...credentials.passwords]).toEqual([['created-1', 's3cret']])
  expect(JSON.stringify(getActivePinia()?.state.value)).not.toContain('s3cret')
  expect(wrapper.find('.editor').exists()).toBe(false)
})

test('without a keyring it explains why, and an empty password still saves the host', async () => {
  const { credentials, wrapper, click, submit } = await mountHosts()
  await click('[data-host=a] [name=edit]')
  await wrapper.get(password).setValue('s3cret')
  credentials.error = codedError('credentials.keyring_unavailable', 'no service')
  await submit('.editor form')
  const explained = wrapper.get('.editor [role=alert]').text()
  expect(explained).toContain('Pegasus never writes passwords to a file')
  expect(explained).not.toContain('s3cret')
  await wrapper.get(password).setValue('')
  await submit('.editor form')
  expect(wrapper.find('.editor').exists()).toBe(false)
})

test('shows that a password is saved, never which, and removes it', async () => {
  const { credentials, wrapper, click } = await mountHosts()
  credentials.passwords.set('a', 's3cret')
  await click('[data-host=a] [name=edit]')
  expect(wrapper.get('.editor [role=status]').text()).toBe('A password is saved.')
  expect(wrapper.get<HTMLInputElement>(password).element.value).toBe('')
  credentials.error = codedError('credentials.not_forgotten')
  await click('[name=forget-password]')
  expect(wrapper.get('.editor [role=alert]').text()).toContain('could not be removed')
  expect(wrapper.find('.editor [role=status]').exists()).toBe(true)
  credentials.error = null
  await click('[name=forget-password]')
  expect(credentials.passwords.size).toBe(0)
  expect(wrapper.find('.editor [role=status]').exists()).toBe(false)
})
