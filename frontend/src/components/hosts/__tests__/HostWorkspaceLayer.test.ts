import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import HostWorkspaceLayer from '../HostWorkspaceLayer.vue'
import { DeferredTerminalService } from './DeferredTerminalService'
import { type MountedHosts, mountHosts } from './mountHosts'

/** The panel of the requested host, told apart from the connection form under it. */
const panel = '.host-layer .attempt'
const heading = '.host-layer h1'
const prompt = '[role=dialog]'
const secret = '[name=credential]'

function mountWindow(terminal?: DeferredTerminalService) {
  return mountHosts(terminal, HostWorkspaceLayer, true)
}

/** Clicks a host whose password is saved. */
async function connectTo(mounted: MountedHosts, id: string): Promise<void> {
  await mounted.click(`[data-host=${id}] [name=connect]`)
  mounted.credentials.succeed(id)
  await flushPromises()
}

/** Clicks the first host, which has no saved password, and types it. */
async function answeringFirstHost() {
  const mounted = await mountWindow()
  await mounted.click('[data-host=a] [name=connect]')
  mounted.credentials.ask()
  await flushPromises()
  await mounted.wrapper.get(secret).setValue('s3cret')
  await mounted.submit(prompt)
  return mounted
}

test('a host with a saved password opens a tab with one click', async () => {
  const mounted = await mountWindow()
  await connectTo(mounted, 'b')
  const { credentials, terminal, screens, wrapper } = mounted
  expect(credentials.opened).toEqual(['b'])
  expect(terminal.logins).toEqual([])
  expect(wrapper.find(prompt).exists()).toBe(false)
  expect(wrapper.find(panel).exists()).toBe(false)
  expect(wrapper.get('[role=tab]').text()).toContain('web-1')
  terminal.print('$ ')
  expect(screens[0]?.drawn).toBe('$ ')
})

test('without one the password is asked for, and the tab shows itself', async () => {
  const { credentials, screens, wrapper } = await answeringFirstHost()
  expect(credentials.answers).toEqual([{ id: 'q1', secret: 's3cret', save: false }])
  expect(wrapper.find(prompt).exists()).toBe(false)
  expect(wrapper.get(`${panel} [role=status]`).text()).toBe('Connecting…')
  credentials.succeed('a')
  await flushPromises()
  expect(wrapper.find(panel).exists()).toBe(false)
  expect(screens[0]?.focused).toBe(true)
})

test('the same host opens in as many tabs as asked', async () => {
  const mounted = await mountWindow()
  await connectTo(mounted, 'a')
  await connectTo(mounted, 'a')
  expect(mounted.wrapper.findAll('[role=tab]')).toHaveLength(2)
  expect(mounted.screens.map((screen) => screen.disposed)).toEqual([false, false])
  expect(mounted.terminal.closed).toEqual([])
})

test('a failed connection is explained, and only on its host', async () => {
  const { credentials, wrapper, click } = await mountWindow()
  await click('[data-host=a] [name=connect]')
  credentials.fail('a', 'terminal.unreachable')
  await flushPromises()
  expect(wrapper.get(`${panel} [role=alert]`).text()).toContain('The server did not answer.')
  await click(`${panel} [name=retry]`)
  expect(credentials.opened).toEqual(['a', 'a'])
  expect(wrapper.find(`${panel} [role=alert]`).exists()).toBe(false)
  await click('[data-host=b] [name=connect]')
  expect(wrapper.get(heading).text()).toBe('Connect to web-1')
  await click(`${panel} [name=cancel]`)
  expect(wrapper.find(panel).exists()).toBe(false)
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
    expect(mounted.wrapper.find('.host-layer').exists()).toBe(false)
  },
)

test.each(['[name=add-host]', '[data-host=b] [name=edit]'])(
  'clicking a host over the editor (%s) connects to it',
  async (opener) => {
    const { credentials, wrapper, click } = await mountWindow()
    await click(opener)
    await click('[data-host=a] [name=connect]')
    expect(wrapper.find('.editor').exists()).toBe(false)
    expect(credentials.opened).toEqual(['a'])
  },
)

test('a host picked while another connects connects on its own', async () => {
  const { credentials, wrapper, click } = await mountWindow()
  await click('[data-host=a] [name=connect]')
  await click('[data-host=b] [name=connect]')
  expect(credentials.opened).toEqual(['a', 'b'])
  credentials.succeed('a')
  await flushPromises()
  expect(wrapper.get(heading).text()).toBe('Connect to web-1')
  credentials.fail('b', 'terminal.unreachable')
  await flushPromises()
  expect(wrapper.find(`${panel} [role=alert]`).exists()).toBe(true)
  expect(wrapper.findAll('[role=tab]')).toHaveLength(1)
})

test('a connection arriving behind a password prompt takes neither focus nor keys', async () => {
  const terminal = new DeferredTerminalService()
  const { credentials, wrapper, screens, click, submit } = await mountWindow(terminal)
  await wrapper.get('[name=server]').setValue('deploy@203.0.113.7')
  await wrapper.get('form.login [name=password]').setValue('other')
  await submit('form.login')
  await click('[data-host=a] [name=connect]')
  credentials.ask()
  await flushPromises()
  const password = wrapper.get<HTMLInputElement>(secret)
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

test('after any gesture the panel says the session opened, and focuses nothing', async () => {
  const { credentials, wrapper, screens, click } = await answeringFirstHost()
  await click('.host-layer')
  credentials.succeed('a')
  await flushPromises()
  expect(wrapper.get(`${panel} [role=status]`).text()).toBe('The session is open in a new tab.')
  expect(screens[0]?.focused).toBe(false)
  await click('[name=show-session]')
  expect(wrapper.find(panel).exists()).toBe(false)
  expect(screens[0]?.focused).toBe(true)
  expect(credentials.opened).toEqual(['a'])
})

test('an editor open over the panel stays, and the panel under it is told', async () => {
  const { credentials, wrapper, click } = await answeringFirstHost()
  await click('[data-host=b] [name=edit]')
  credentials.succeed('a')
  await flushPromises()
  expect(wrapper.find('.editor').exists()).toBe(true)
  await click('.editor [name=close]')
  expect(wrapper.find('[name=show-session]').exists()).toBe(true)
  await click('[data-tab] [name=close-tab]')
  expect(wrapper.find(panel).exists()).toBe(false)
})

// Regression for issue #5: the question of a host the user had left opened anyway.
test.each([
  ['closing its panel', `${panel} [name=cancel]`],
  ['picking another host', '[data-host=b] [name=connect]'],
])('after %s, a rejected saved password asks nothing', async (_, leave) => {
  const { credentials, wrapper, click } = await mountWindow()
  await click('[data-host=a] [name=connect]')
  await click(leave)
  credentials.ask({ attempt: 2, reason: 'rejected', saved: true })
  await flushPromises()
  expect(wrapper.find(prompt).exists()).toBe(false)
  expect(credentials.dismissed).toEqual(['q1'])
  await click('[data-host=a] [name=connect]')
  credentials.ask({ questionId: 'q2' })
  await flushPromises()
  expect(wrapper.find(prompt).exists()).toBe(true)
})

test('an editor with something typed stays when the user picks a tab', async () => {
  const mounted = await mountWindow()
  await connectTo(mounted, 'a')
  await mounted.click('[data-host=b] [name=edit]')
  await mounted.wrapper.get('[name=host-name]').setValue('web-2')
  await mounted.click('[data-tab] [name=activate-tab]')
  expect(mounted.wrapper.get('.editor').text()).toContain('Changes not saved')
  await mounted.click('.editor [name=close]')
  expect(mounted.wrapper.find('.editor').exists()).toBe(false)
})

test('a server typed in New connection becomes the draft of a host', async () => {
  const { hosts, wrapper, click, submit } = await mountWindow()
  await wrapper.get('[name=server]').setValue('ops@10.0.0.3:2200')
  await click('[name=save-as-host]')
  expect(wrapper.get<HTMLInputElement>('[name=host-user]').element.value).toBe('ops')
  await wrapper.get('[name=host-name]').setValue('cache')
  await submit('#host-form')
  expect(hosts.hosts.at(-1)).toMatchObject({ name: 'cache', address: '10.0.0.3', port: 2200 })
})
