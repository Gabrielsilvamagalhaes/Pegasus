import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { mountLostTab } from './mountLostTab'

const unreachable = codedError('terminal.unreachable')

enableAutoUnmount(afterEach)

describe('a lost connection', () => {
  beforeEach(() => vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval', 'Date'] }))
  afterEach(() => vi.useRealTimers())

  it('counts down under the terminal, in place of the card over it', async () => {
    const { reconnects, wrapper, lose, pass, strip } = await mountLostTab()
    expect(wrapper.find('.strip').exists()).toBe(false)
    reconnects.error = unreachable
    await lose()
    expect(strip()).toContain('Connection to web-1 lost')
    expect(strip()).toContain('Next try in 2 s.')
    expect(wrapper.get('.detail').text()).toBe('Next try in 2 s')
    expect(wrapper.find('.reconnect').exists()).toBe(false)
    expect(wrapper.get('.tab .mark').classes()).toContain('calm')
    await pass(1)
    expect(strip()).toContain('Next try in 1 s.')
  })

  it('goes on in the same terminal, with a note and without the old keys', async () => {
    const { terminal, reconnects, screens, wrapper, lose } = await mountLostTab()
    terminal.print('$ make', 'old')
    const [screen] = screens
    if (screen) screen.running = { command: 'make' }
    reconnects.hold()
    await lose()
    screen?.type('rm -rf build\r')
    reconnects.release()
    await flushPromises()
    terminal.print('$ ', 'new-1')
    expect(screens).toHaveLength(1)
    expect(screen?.drawn).toMatch(
      /^\$ make\n\[Connection lost at .+, back at .+\. This is a new session\. make was running and may not have finished\. It was not started again\.\]\n\$ $/,
    )
    expect(terminal.typed).toEqual([])
    screen?.type('ls')
    expect(terminal.typed).toEqual(['ls'])
    expect(wrapper.find('.strip').exists()).toBe(false)
  })

  it('says that the computer is offline', async () => {
    const { reconnects, network, lose, strip, wrapper } = await mountLostTab()
    reconnects.error = unreachable
    network.turn(false)
    await lose()
    // The first try goes out anyway: the system can be wrong about the network.
    expect(strip()).toContain('Your computer is offline')
    expect(wrapper.get('.detail').text()).toBe('Offline')
  })

  it('stops, and goes on, as the user says', async () => {
    const { reconnects, wrapper, lose, click, pass, strip } = await mountLostTab()
    reconnects.error = unreachable
    await lose()
    await click('stop-trying')
    await pass(60)
    expect(strip()).toContain('You stopped the tries.')
    expect(reconnects.calls).toHaveLength(1)
    expect(wrapper.get('.tab .mark').classes()).not.toContain('calm')
    await click('reconnect-now')
    expect(strip()).toContain('Next try in')
    reconnects.error = null
    await click('try-now')
    expect(wrapper.find('.strip').exists()).toBe(false)
  })

  it('says why it cannot log in', async () => {
    const { reconnects, lose, strip } = await mountLostTab()
    reconnects.failures = [codedError('terminal.auth_rejected')]
    await lose()
    expect(strip()).toContain('The server refused the saved password.')
  })

  it('tells of another reason than the password', async () => {
    const { reconnects, lose, strip } = await mountLostTab()
    reconnects.failures = [codedError('terminal.host_key_rejected')]
    await lose()
    expect(strip()).not.toContain('saved password')
    expect(strip()).toContain('Pegasus does not try again by itself.')
  })

  it('asks for a password that is not saved, and keeps it nowhere', async () => {
    const { reconnects, tabs, wrapper, lose } = await mountLostTab()
    reconnects.failures = [codedError('reconnect.credential_needed')]
    await lose()
    const field = wrapper.get<HTMLInputElement>('[name=lost-password]')
    expect(document.activeElement).not.toBe(field.element)
    await wrapper.get('form[aria-label="Log in to web-1 again"]').trigger('submit')
    expect(reconnects.calls).toHaveLength(1)
    await field.setValue('s3cret')
    await wrapper.get('form[aria-label="Log in to web-1 again"]').trigger('submit')
    expect(field.element.value).toBe('')
    await flushPromises()
    expect(reconnects.secrets).toEqual(['s3cret'])
    expect(tabs.tabs[0]?.sessionId).toBe('new-1')
    expect(useSecretEntryStore().interrupted).toBeNull()
  })

  it('can do without the password for now', async () => {
    const { reconnects, lose, click, strip } = await mountLostTab({ hostId: '' })
    await lose()
    expect(reconnects.calls).toMatchObject([{ way: 'check' }])
    await click('not-now')
    expect(strip()).toContain('You stopped the tries.')
    expect(useSecretEntryStore().interrupted).toBeNull()
  })

  it('leaves the other tab on screen, and the focus where it is', async () => {
    const { terminal, tabs, reconnects, wrapper, lose } = await mountLostTab()
    tabs.showNewConnection()
    await flushPromises()
    const field = wrapper.get<HTMLInputElement>('[name=server]')
    field.element.focus()
    reconnects.hold()
    await lose()
    // The backend tells of the session before the call returns.
    terminal.announce({
      ...(tabs.tabs[0] as (typeof tabs.tabs)[0]),
      sessionId: 'new-1',
      replaces: 'old',
    })
    expect(tabs.tabs).toHaveLength(1)
    reconnects.release()
    await flushPromises()
    expect(tabs.tabs[0]?.sessionId).toBe('new-1')
    expect(tabs.activeTabId).toBeNull()
    expect(document.activeElement).toBe(field.element)
  })

  it('tells it in the box of its own terminal when others are beside it', async () => {
    const { terminal, tabs, reconnects, wrapper, lose } = await mountLostTab()
    const [first] = tabs.tabs
    const second = tabs.adopt(terminal, liveSession('other', { address: '10.0.0.2' }))
    tabs.splits = [{ way: 'row', share: 0.5, first: first?.tabId ?? '', second }]
    tabs.activate(second)
    reconnects.error = unreachable
    await lose()
    expect(wrapper.findAll('.strip')).toHaveLength(1)
    expect(wrapper.find(`[data-panel="${first?.tabId}"] .terminal .strip`).exists()).toBe(true)
    expect(tabs.activeTabId).toBe(second)
    reconnects.error = null
    await wrapper.get('.strip').trigger('pointerdown')
    expect(tabs.activeTabId).toBe(first?.tabId)
    expect(tabs.splits).toHaveLength(1)
  })

  it('keeps what switches a session away from the bar until there is one', async () => {
    const { reconnects, wrapper, lose } = await mountLostTab()
    reconnects.error = unreachable
    await lose()
    expect(wrapper.find('.ended').exists()).toBe(false)
  })
})
