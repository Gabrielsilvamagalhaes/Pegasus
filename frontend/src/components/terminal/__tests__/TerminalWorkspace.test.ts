import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { terminalScreenKey } from '../../../services/terminal/terminalScreen'
import { terminalServiceKey } from '../../../services/terminal/terminalService'
import TerminalWorkspace from '../TerminalWorkspace.vue'

function mountWorkspace(translations = createTranslations()) {
  const service = new FakeTerminalService()
  const screen = new FakeTerminalScreen()
  const wrapper = mount(TerminalWorkspace, {
    global: {
      plugins: [translations],
      provide: {
        [terminalServiceKey as symbol]: service,
        [terminalScreenKey as symbol]: () => screen,
      },
    },
  })
  return { service, screen, wrapper }
}

async function submitLogin(wrapper: VueWrapper): Promise<void> {
  await wrapper.get('[name=address]').setValue('203.0.113.7')
  await wrapper.get('[name=port]').setValue('2222')
  await wrapper.get('[name=user]').setValue('deploy')
  await wrapper.get('[name=password]').setValue('s3cret')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
}

test('submitting the form opens a terminal on that server', async () => {
  const { service, screen, wrapper } = mountWorkspace()
  await submitLogin(wrapper)
  expect(service.logins).toEqual([
    {
      address: '203.0.113.7',
      port: 2222,
      user: 'deploy',
      password: 's3cret',
      size: { columns: 80, rows: 24 },
    },
  ])
  expect(wrapper.text()).toContain('deploy@203.0.113.7:2222')
  service.print('$ ')
  expect(screen.drawn).toBe('$ ')
})

test('a failure is explained, empties the password and keeps the rest', async () => {
  const { service, wrapper } = mountWorkspace()
  service.openError = new Error('x', {
    cause: { code: 'terminal.auth_rejected', detail: 'refused' },
  })
  await submitLogin(wrapper)
  expect(wrapper.get('[role=alert]').text()).toBe('The server refused this user and password.')
  expect(wrapper.get<HTMLInputElement>('[name=password]').element.value).toBe('')
  expect(wrapper.get<HTMLInputElement>('[name=address]').element.value).toBe('203.0.113.7')
})

test('a failure without translation shows its detail', async () => {
  const { service, wrapper } = mountWorkspace()
  service.openError = new Error('x', { cause: { code: 'terminal.brand_new', detail: 'no pty' } })
  await submitLogin(wrapper)
  expect(wrapper.get('[role=alert]').text()).toBe('Something went wrong: no pty')
})

test('a failure of another feature is explained with its own messages', async () => {
  const translations = createTranslations()
  translations.global.mergeLocaleMessage('en', {
    hostkeys: { errors: { changed: 'Expected {known}, got {presented}.' } },
  })
  const { service, wrapper } = mountWorkspace(translations)
  const params = { known: 'SHA256:old', presented: 'SHA256:new' }
  service.openError = new Error('x', { cause: { code: 'hostkeys.changed', detail: 'd', params } })
  await submitLogin(wrapper)
  expect(wrapper.get('[role=alert]').text()).toBe('Expected SHA256:old, got SHA256:new.')
})

test('an ended session says why and leads back to the form', async () => {
  const { service, screen, wrapper } = mountWorkspace()
  await submitLogin(wrapper)
  service.end('exited')
  await flushPromises()
  expect(wrapper.get('[role=status]').text()).toBe('The remote shell exited.')
  expect(screen.disposed).toBe(false)
  await wrapper.get('button').trigger('click')
  expect(wrapper.find('form').exists()).toBe(true)
  expect(screen.disposed).toBe(true)
})

test('disconnect closes the session', async () => {
  const { service, wrapper } = mountWorkspace()
  await submitLogin(wrapper)
  await wrapper.get('button').trigger('click')
  await flushPromises()
  expect(service.closed).toEqual(['fake-session'])
  expect(wrapper.get('[role=status]').text()).toBe('Session closed.')
})
