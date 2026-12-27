import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { mountHosts } from './mountHosts'

async function connectTo(id: string) {
  const mounted = await mountHosts()
  await mounted.click(`[data-host=${id}] [name=connect]`)
  await mounted.wrapper.get('[name=host-password]').setValue('s3cret')
  await mounted.submit('form')
  return mounted
}

test('clicking a host asks for the password and opens a terminal', async () => {
  const { terminal, screen, wrapper } = await connectTo('b')
  expect(terminal.logins).toEqual([
    {
      address: '10.0.0.2',
      port: 2222,
      user: 'deploy',
      password: 's3cret',
      size: { columns: 80, rows: 24 },
    },
  ])
  expect(wrapper.find('[name=host-password]').exists()).toBe(false)
  terminal.print('$ ')
  expect(screen.drawn).toBe('$ ')
})

test('a refused password is explained, and only on its host', async () => {
  const { terminal, wrapper, click, submit } = await mountHosts()
  terminal.openError = new Error('x', { cause: { code: 'terminal.auth_rejected', detail: 'no' } })
  await click('[data-host=a] [name=connect]')
  await submit('form')
  expect(wrapper.get('[role=alert]').text()).toBe('The server refused this user and password.')
  await click('[data-host=b] [name=connect]')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  await click('[name=cancel]')
  expect(wrapper.find('form').exists()).toBe(false)
})

test('a live session is not dropped by clicking another host', async () => {
  const { terminal, screen, wrapper, click } = await connectTo('a')
  await click('[data-host=b] [name=connect]')
  expect(wrapper.text()).toContain('Disconnect this session to connect to web-1.')
  expect(terminal.closed).toEqual([])
  expect(screen.disposed).toBe(false)
  terminal.end('exited')
  await flushPromises()
  await click('.bar button')
  expect(wrapper.get('h1').text()).toBe('Connect to web-1')
})

test('after a session ends, clicking a host asks for its password', async () => {
  const { terminal, wrapper, click } = await connectTo('a')
  terminal.end('exited')
  await flushPromises()
  await click('[data-host=b] [name=connect]')
  expect(wrapper.get('h1').text()).toBe('Connect to web-1')
})

test('editing keeps the session running underneath', async () => {
  const { screen, wrapper, click } = await connectTo('a')
  await click('[data-host=b] [name=edit]')
  expect(wrapper.get('.live').attributes('inert')).toBeDefined()
  await click('[name=close]')
  expect(screen.disposed).toBe(false)
})
