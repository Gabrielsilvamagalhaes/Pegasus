import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import HostWorkspaceLayer from '../HostWorkspaceLayer.vue'
import { DeferredTerminalService } from './DeferredTerminalService'
import { type MountedHosts, mountHosts } from './mountHosts'

/** The prompt, told apart from the connection form under it. */
const prompt = '.host-layer form'
const heading = '.host-layer h1'
const submitButton = '.host-layer [type=submit]'

function mountWindow(terminal?: DeferredTerminalService) {
  return mountHosts(terminal, HostWorkspaceLayer, true)
}

async function connectTo(mounted: MountedHosts, id: string): Promise<void> {
  await mounted.click(`[data-host=${id}] [name=connect]`)
  await mounted.wrapper.get('[name=host-password]').setValue('s3cret')
  await mounted.submit(prompt)
}

test('clicking a host asks for the password and opens a tab', async () => {
  const mounted = await mountWindow()
  await connectTo(mounted, 'b')
  const { terminal, screens, wrapper } = mounted
  expect(terminal.logins).toEqual([
    {
      hostId: 'b',
      label: 'web-1',
      address: '10.0.0.2',
      port: 2222,
      user: 'deploy',
      password: 's3cret',
      size: { columns: 80, rows: 24 },
    },
  ])
  expect(wrapper.find('[name=host-password]').exists()).toBe(false)
  expect(wrapper.get('[role=tab]').text()).toBe('web-1')
  terminal.print('$ ')
  expect(screens[0]?.drawn).toBe('$ ')
})

test('the same host opens in as many tabs as asked', async () => {
  const mounted = await mountWindow()
  await connectTo(mounted, 'a')
  await connectTo(mounted, 'a')
  expect(mounted.wrapper.findAll('[role=tab]')).toHaveLength(2)
  expect(mounted.screens.map((screen) => screen.disposed)).toEqual([false, false])
  expect(mounted.terminal.closed).toEqual([])
})

test('a refused password is explained, and only on its host', async () => {
  const { terminal, wrapper, click, submit } = await mountWindow()
  terminal.openError = new Error('x', { cause: { code: 'terminal.auth_rejected', detail: 'no' } })
  await click('[data-host=a] [name=connect]')
  await submit(prompt)
  expect(wrapper.get('[role=alert]').text()).toBe('The server refused this user and password.')
  await click('[data-host=b] [name=connect]')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  await click('[name=cancel]')
  expect(wrapper.find(prompt).exists()).toBe(false)
})

test.each(['[data-host=b] [name=connect]', '[data-host=b] [name=edit]'])(
  'a terminal covered by %s takes no input and keeps running',
  async (opener) => {
    const mounted = await mountWindow()
    await connectTo(mounted, 'a')
    const workspace = () => mounted.wrapper.get('.workspace').attributes('inert')
    expect(workspace()).toBeUndefined()
    await mounted.click(opener)
    expect(workspace()).toBeDefined()
    expect(mounted.screens[0]?.disposed).toBe(false)
    await mounted.click('[data-tab] [name=activate-tab]')
    expect(mounted.wrapper.find(prompt).exists()).toBe(opener.includes('edit'))
  },
)

test.each(['[name=add-host]', '[data-host=b] [name=edit]'])(
  'clicking a host over the editor (%s) asks for its password',
  async (opener) => {
    const { wrapper, click } = await mountWindow()
    await click(opener)
    await click('[data-host=a] [name=connect]')
    expect(wrapper.find('.editor').exists()).toBe(false)
    expect(wrapper.find('[name=host-password]').exists()).toBe(true)
  },
)

test('a host picked while another connects connects on its own', async () => {
  const terminal = new DeferredTerminalService()
  const { wrapper, click, submit } = await mountWindow(terminal)
  await click('[data-host=a] [name=connect]')
  await submit(prompt)
  expect(wrapper.get(submitButton).text()).toBe('Connecting…')
  await click('[data-host=b] [name=connect]')
  expect(wrapper.get(submitButton).attributes('disabled')).toBeUndefined()
  await submit(prompt)
  expect(terminal.logins).toHaveLength(2)
  terminal.succeed()
  await flushPromises()
  expect(wrapper.get(heading).text()).toBe('Connect to web-1')
  terminal.fail('terminal.unreachable')
  await flushPromises()
  expect(wrapper.find('.host-layer [role=alert]').exists()).toBe(true)
  expect(wrapper.findAll('[role=tab]')).toHaveLength(1)
})

test('a connection arriving behind a password prompt takes neither focus nor keys', async () => {
  const terminal = new DeferredTerminalService()
  const { wrapper, screens, click, submit } = await mountWindow(terminal)
  await wrapper.get('[name=address]').setValue('203.0.113.7')
  await wrapper.get('[name=user]').setValue('deploy')
  await submit('.workspace form')
  await click('[data-host=a] [name=connect]')
  const password = wrapper.get<HTMLInputElement>('[name=host-password]')
  await password.setValue('s3c')
  terminal.succeed()
  await flushPromises()
  expect(wrapper.findAll('[role=tab]')).toHaveLength(1)
  expect(password.element.isConnected).toBe(true)
  expect(document.activeElement).toBe(password.element)
  expect(password.element.value).toBe('s3c')
  expect(screens[0]?.focused).toBe(false)
  expect(terminal.typed).toEqual([])
})

async function connectingToFirstHost() {
  const terminal = new DeferredTerminalService()
  const mounted = await mountWindow(terminal)
  await mounted.click('[data-host=a] [name=connect]')
  await mounted.wrapper.get('[name=host-password]').setValue('s3cret')
  await mounted.submit(prompt)
  return { ...mounted, terminal }
}

test.each([
  ['a click on the prompt background', '.host-layer', 'click', {}],
  ['a modifier key', '[name=host-password]', 'keydown', { key: 'Shift' }],
])('after %s the prompt says the session opened', async (_, selector, event, options) => {
  const { terminal, wrapper, screens, click } = await connectingToFirstHost()
  await wrapper.get(selector).trigger(event, options)
  terminal.succeed()
  await flushPromises()
  expect(wrapper.find('[name=host-password]').exists()).toBe(false)
  expect(wrapper.find(submitButton).exists()).toBe(false)
  expect(wrapper.get('.host-layer [role=status]').text()).toBe('The session is open in a new tab.')
  expect(screens[0]?.focused).toBe(false)
  await click('[name=show-session]')
  expect(wrapper.find(prompt).exists()).toBe(false)
  expect(screens[0]?.focused).toBe(true)
  expect(terminal.logins).toHaveLength(1)
})

test('a session opening while its password is retyped focuses no terminal', async () => {
  const { terminal, wrapper, screens } = await connectingToFirstHost()
  await wrapper.get('[name=host-password]').setValue('s3c')
  terminal.succeed()
  await flushPromises()
  expect(document.activeElement).toBe(document.body)
  expect(screens[0]?.focused).toBe(false)
  expect(wrapper.get('.workspace').attributes('inert')).toBeDefined()
  expect(terminal.typed).toEqual([])
})

test('an editor open over the prompt stays, and the prompt under it is told', async () => {
  const { terminal, wrapper, click } = await connectingToFirstHost()
  await click('[data-host=b] [name=edit]')
  terminal.succeed()
  await flushPromises()
  expect(wrapper.find('.editor').exists()).toBe(true)
  await click('.editor [name=close]')
  expect(wrapper.find('[name=host-password]').exists()).toBe(false)
  expect(wrapper.find('[name=show-session]').exists()).toBe(true)
})

test('closing the announced tab brings the password prompt back', async () => {
  const { terminal, wrapper, click } = await connectingToFirstHost()
  await click('.host-layer')
  terminal.succeed()
  await flushPromises()
  await click('[data-tab] [name=close-tab]')
  expect(wrapper.find('[name=host-password]').exists()).toBe(true)
})
