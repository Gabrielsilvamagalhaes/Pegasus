import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { hostKeysOf, mountStartScreen } from './mountStartScreen'

const card = (id: string) => `[data-card=${id}]`

test('a card says who and where the host is, its tags and the last connection', async () => {
  const { wrapper, connections } = await mountStartScreen()
  connections.note('b', Date.now() - 2.5 * 3_600_000)
  await flushPromises()
  expect(hostKeysOf(wrapper)).toEqual(['b', 'a'])
  const used = wrapper.get(card('b')).text()
  for (const said of ['web-1', 'deploy@10.0.0.2:2222', 'Prod', 'Last connected 2 hours ago']) {
    expect(used).toContain(said)
  }
  expect(wrapper.get(`${card('b')} time`).attributes('title')).toBeTruthy()
  expect(wrapper.get(card('a')).text()).toContain('Not connected yet')
})

test('a click connects in the card, over no panel, and shows the tab', async () => {
  const { wrapper, credentials, click } = await mountStartScreen()
  await click(`${card('a')} [name=connect-card]`)
  expect(wrapper.find('.host-layer').exists()).toBe(false)
  expect(wrapper.get(`${card('a')} [role=status]`).text()).toBe('Connecting…')
  credentials.succeed('a')
  await flushPromises()
  expect(wrapper.find('[name=server]').exists()).toBe(false)
  expect(wrapper.get('[role=tab]').text()).toContain('db-1')
})

test('a connection can be cancelled', async () => {
  const { wrapper, credentials, click } = await mountStartScreen()
  await click(`${card('a')} [name=connect-card]`)
  await click(`${card('a')} [name=cancel-card]`)
  expect(wrapper.get(card('a')).text()).toContain('Not connected yet')
  credentials.succeed('a')
  await flushPromises()
  expect(wrapper.findAll('[role=tab]')).toHaveLength(0)
})

test('a failure is explained in its card, with a way to try again', async () => {
  const { wrapper, credentials, click } = await mountStartScreen()
  await click(`${card('a')} [name=connect-card]`)
  credentials.fail('a', 'terminal.unreachable')
  await flushPromises()
  expect(wrapper.get(`${card('a')} [role=alert]`).text()).toContain('The server did not answer.')
  await click(`${card('a')} [name=retry-card]`)
  expect(credentials.opened).toEqual(['a', 'a'])
  expect(wrapper.find(`${card('a')} [role=alert]`).exists()).toBe(false)
})

test('an open host leads to its tab, and a click opens one more', async () => {
  const { wrapper, credentials, click } = await mountStartScreen()
  const open = async () => {
    await click(`${card('a')} [name=connect-card]`)
    credentials.succeed('a')
    await flushPromises()
    await click('[name=new-tab]')
  }
  await open()
  expect(wrapper.get(card('a')).text()).toContain('Open now')
  await open()
  expect(wrapper.get(card('a')).text()).toContain('2 tabs open')
  await click(`${card('a')} [name=show-card-tab]`)
  expect(wrapper.find('[name=server]').exists()).toBe(false)
})

test('the gear opens the settings of the host', async () => {
  const { click } = await mountStartScreen()
  await click(`${card('b')} [name=edit-card]`)
  expect(useHostStore().editing?.host?.id).toBe('b')
})
