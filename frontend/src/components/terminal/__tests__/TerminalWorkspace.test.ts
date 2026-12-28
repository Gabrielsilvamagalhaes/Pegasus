import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { mountWorkspace, submitLogin } from '../../tabs/__tests__/mountWorkspace'

test('submitting the form opens a tab with a terminal on that server', async () => {
  const { terminal, screens, wrapper } = await mountWorkspace()
  await submitLogin(wrapper)
  expect(terminal.logins).toEqual([
    {
      address: '203.0.113.7',
      port: 2222,
      user: 'deploy',
      password: 's3cret',
      size: { columns: 80, rows: 24 },
    },
  ])
  expect(wrapper.text()).toContain('deploy@203.0.113.7:2222')
  expect(wrapper.find('[name=server]').exists()).toBe(false)
  terminal.print('$ ')
  expect(screens[0]?.drawn).toBe('$ ')
})

test('a failure is explained, empties the password and keeps the rest', async () => {
  const { terminal, wrapper } = await mountWorkspace()
  terminal.openError = new Error('x', {
    cause: { code: 'terminal.auth_rejected', detail: 'refused' },
  })
  await submitLogin(wrapper)
  expect(wrapper.get('[role=alert]').text()).toBe('The server refused this user and password.')
  expect(wrapper.get<HTMLInputElement>('[name=password]').element.value).toBe('')
  const server = wrapper.get<HTMLInputElement>('[name=server]').element
  expect(server.value).toBe('deploy@203.0.113.7:2222')
})

// Regression for issue #18 (f27): nothing happened and nothing said why.
test('submitting again without a password says that it was cleared', async () => {
  const { terminal, wrapper } = await mountWorkspace()
  terminal.openError = new Error('x', { cause: { code: 'terminal.auth_rejected', detail: '' } })
  await submitLogin(wrapper)
  expect(wrapper.text()).not.toContain('Type the password again')
  await wrapper.get('form.login').trigger('submit')
  expect(terminal.logins).toHaveLength(1)
  expect(wrapper.text()).toContain('Type the password again: it was cleared')
  await wrapper.get('[name=password]').setValue('other')
  expect(wrapper.text()).not.toContain('Type the password again')
  await wrapper.get('form.login').trigger('submit')
  await flushPromises()
  expect(terminal.logins).toHaveLength(2)
})

test('a failure without translation shows its detail', async () => {
  const { terminal, wrapper } = await mountWorkspace()
  terminal.openError = new Error('x', { cause: { code: 'terminal.brand_new', detail: 'no pty' } })
  await submitLogin(wrapper)
  expect(wrapper.get('[role=alert]').text()).toBe('Something went wrong: no pty')
})

test('a failure of another feature is explained with its own messages', async () => {
  const translations = createTranslations()
  translations.global.mergeLocaleMessage('en', {
    hostkeys: { errors: { changed: 'Expected {known}, got {presented}.' } },
  })
  const { terminal, wrapper } = await mountWorkspace({ translations })
  const params = { known: 'SHA256:old', presented: 'SHA256:new' }
  terminal.openError = new Error('x', { cause: { code: 'hostkeys.changed', detail: 'd', params } })
  await submitLogin(wrapper)
  expect(wrapper.get('[role=alert]').text()).toBe('Expected SHA256:old, got SHA256:new.')
})

test('an ended session says why and its tab closes back to the form', async () => {
  const { terminal, screens, wrapper, click } = await mountWorkspace()
  await submitLogin(wrapper)
  terminal.end('exited')
  await click('[name=font-larger]')
  expect(wrapper.get('[role=status]').text()).toBe('The remote shell exited.')
  expect(screens[0]?.disposed).toBe(false)
  await click('[name=close-session-tab]')
  expect(wrapper.find('[name=server]').exists()).toBe(true)
  expect(screens[0]?.disposed).toBe(true)
})

test('disconnect closes the session and keeps its tab', async () => {
  const { terminal, wrapper, click } = await mountWorkspace()
  await submitLogin(wrapper)
  await click('[name=disconnect]')
  expect(terminal.closed).toEqual(['fake-session'])
  expect(wrapper.get('[role=status]').text()).toBe('Session closed.')
  expect(wrapper.findAll('[data-tab]')).toHaveLength(1)
})

test('a session opened by the backend gets a tab without taking the screen', async () => {
  const { terminal, screens, wrapper, click } = await mountWorkspace()
  terminal.announce(liveSession('agent-1', { opener: 'agent', label: 'web-9' }))
  await flushPromises()
  await click('[data-tab] [name=activate-tab]')
  terminal.print('hello', 'agent-1')
  expect(wrapper.get('[role=tab]').text()).toContain('web-9')
  expect(screens[0]?.drawn).toBe('hello')
})
