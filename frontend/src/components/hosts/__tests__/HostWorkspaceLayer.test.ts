import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { DeferredTerminalService } from './DeferredTerminalService'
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

test.each(['[name=add-host]', '[data-host=b] [name=edit]'])(
  'clicking a host over the editor (%s) asks for its password',
  async (opener) => {
    const { wrapper, click } = await mountHosts()
    await click(opener)
    await click('[data-host=a] [name=connect]')
    expect(wrapper.find('.editor').exists()).toBe(false)
    expect(wrapper.find('[name=host-password]').exists()).toBe(true)
  },
)

async function clickSecondWhileFirstConnects() {
  const terminal = new DeferredTerminalService()
  const mounted = await mountHosts(terminal)
  await mounted.click('[data-host=a] [name=connect]')
  await mounted.submit('form')
  await mounted.click('[data-host=b] [name=connect]')
  return { ...mounted, terminal }
}

const submitButton = '[type=submit]'

test('a host picked while another connects says what it waits for', async () => {
  const { terminal, wrapper, submit } = await clickSecondWhileFirstConnects()
  expect(wrapper.get('[role=status]').text()).toBe('Still connecting to db-1…')
  expect(wrapper.get(submitButton).text()).toBe('Connect')
  expect(wrapper.get(submitButton).attributes('disabled')).toBeDefined()
  expect(wrapper.get('[name=cancel]').attributes('disabled')).toBeUndefined()
  await submit('form')
  expect(terminal.logins).toHaveLength(1)
  terminal.fail('terminal.unreachable')
  await flushPromises()
  expect(wrapper.get('h1').text()).toBe('Connect to web-1')
  expect(wrapper.find('[role=status]').exists()).toBe(false)
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  expect(wrapper.get(submitButton).attributes('disabled')).toBeUndefined()
})

test('cancelling the second host returns to the one connecting', async () => {
  const { terminal, wrapper, click } = await clickSecondWhileFirstConnects()
  await click('[name=cancel]')
  expect(wrapper.get('h1').text()).toBe('Connect to db-1')
  expect(wrapper.get(submitButton).text()).toBe('Connecting…')
  terminal.fail('terminal.unreachable')
  await flushPromises()
  expect(wrapper.find('[role=alert]').exists()).toBe(true)
})
