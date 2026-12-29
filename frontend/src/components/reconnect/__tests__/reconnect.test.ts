import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import {
  codedError,
  FakeCredentialService,
} from '../../../services/credentials/__tests__/FakeCredentialService'
import { credentialServiceKey } from '../../../services/credentials/credentialService'
import { FakeReconnectService } from '../../../services/reconnect/__tests__/FakeReconnectService'
import { reconnectServiceKey } from '../../../services/reconnect/reconnectService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { LiveSession } from '../../../types/terminal/terminal'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import DisconnectedMark from '../DisconnectedMark.vue'
import ReconnectOverlay from '../ReconnectOverlay.vue'

/** A window with one tab on `session`, over fakes. */
async function mountTab(over: Partial<LiveSession> = {}) {
  const fakes = terminalFakes()
  const credential = new FakeCredentialService()
  const reconnecting = new FakeReconnectService()
  const pinia = createPinia()
  setActivePinia(pinia)
  const window = defineComponent(() => () => [
    h(TabBar, { decorations: [DisconnectedMark] }),
    h(TerminalWorkspace, { overlays: [ReconnectOverlay] }),
  ])
  const provide = {
    ...fakes.provide,
    [credentialServiceKey as symbol]: credential,
    [reconnectServiceKey as symbol]: reconnecting,
  }
  const global = { plugins: [pinia, createTranslations()], provide }
  const wrapper = mount(window, { global, attachTo: document.body })
  const tabs = useTabStore()
  tabs.activate(tabs.adopt(fakes.terminal, liveSession('old', over)))
  await flushPromises()
  const submit = async () => {
    await wrapper.get('.reconnect form').trigger('submit')
    await flushPromises()
  }
  const enterPassword = async (password: string) => {
    const input = wrapper.find('.reconnect input[type=password]')
    if (!input.exists()) await wrapper.get('.reconnect [name=reconnect]').trigger('click')
    await wrapper.get('.reconnect input[type=password]').setValue(password)
    await submit()
  }
  return { ...fakes, credential, reconnecting, wrapper, tabs, submit, enterPassword }
}

describe('reconnect', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
  })

  it('shows nothing over a live session', async () => {
    const { wrapper } = await mountTab()
    expect(wrapper.find('.reconnect').exists()).toBe(false)
    expect(wrapper.find('[role=img]').exists()).toBe(false)
  })

  it('marks a lost connection and says why', async () => {
    const { terminal, wrapper } = await mountTab()
    terminal.end('connection_lost', 'old')
    await flushPromises()
    expect(wrapper.get('[role=img]').attributes('aria-label')).toContain('connection lost')
    expect(wrapper.get('.reconnect').text()).toContain('The connection was lost.')
  })

  it('says when the server stopped answering', async () => {
    const { terminal, reconnecting, wrapper } = await mountTab()
    reconnecting.unanswered.add('old')
    terminal.end('connection_lost', 'old')
    await flushPromises()
    expect(wrapper.get('[role=img]').attributes('aria-label')).toContain('stopped answering')
    expect(wrapper.get('.reconnect').text()).toContain('stopped answering')
  })

  it.each([
    ['exited', 'The server ended the session.'],
    ['closed', 'You ended this session.'],
  ] as const)('offers to reconnect an %s session without a mark', async (reason, text) => {
    const { terminal, wrapper } = await mountTab()
    terminal.end(reason, 'old')
    await flushPromises()
    expect(wrapper.find('[role=img]').exists()).toBe(false)
    expect(wrapper.get('.reconnect').text()).toContain(text)
  })

  it('asks for the password again and reconnects in the same tab', async () => {
    const { terminal, wrapper, tabs, enterPassword } = await mountTab()
    terminal.end('connection_lost', 'old')
    await flushPromises()
    expect(terminal.logins).toEqual([])
    await enterPassword('s3cret')
    expect(terminal.logins).toMatchObject([{ address: '10.0.0.1', password: 's3cret' }])
    expect(tabs.tabs).toMatchObject([
      { tabId: 'tab-1', sessionId: 'fake-session', endReason: null },
    ])
    expect(wrapper.find('.reconnect').exists()).toBe(false)
    expect(terminal.typed).toEqual([])
    expect(wrapper.html()).not.toContain('s3cret')
  })

  it('shows why the server refused', async () => {
    const { terminal, wrapper, enterPassword } = await mountTab()
    terminal.end('connection_lost', 'old')
    await flushPromises()
    terminal.openError = codedError('terminal.auth_rejected')
    await enterPassword('wrong')
    expect(wrapper.get('.reconnect [role=alert]').text()).toContain('refused')
  })

  it('reconnects a saved host through the backend, with no password field', async () => {
    const { terminal, credential, wrapper, tabs, submit } = await mountTab({ hostId: 'a' })
    terminal.end('connection_lost', 'old')
    await flushPromises()
    expect(wrapper.find('.reconnect input').exists()).toBe(false)
    await submit()
    expect(wrapper.get('.reconnect button').attributes('disabled')).toBeDefined()
    credential.succeed('a')
    await flushPromises()
    expect(credential.opened).toEqual(['a'])
    expect(credential.reopened).toHaveLength(1)
    expect(terminal.logins).toEqual([])
    expect(tabs.tabs).toMatchObject([{ tabId: 'tab-1', sessionId: 'fake-session' }])
  })

  it('leaves the focus in a field the user is typing in', async () => {
    const { terminal, credential, screens, submit } = await mountTab({ hostId: 'a' })
    terminal.end('connection_lost', 'old')
    await flushPromises()
    await submit()
    const field = document.body.appendChild(document.createElement('input'))
    field.focus()
    credential.succeed('a')
    await flushPromises()
    expect(document.activeElement).toBe(field)
    expect(screens.at(-1)?.focused).toBe(false)
  })

  it('covers the terminal until the user wants to read its output', async () => {
    const { terminal, wrapper } = await mountTab()
    terminal.end('connection_lost', 'old')
    await flushPromises()
    expect(wrapper.get('.disconnected h2').text()).toBe('Session disconnected')
    await wrapper.get('[name=read-output]').trigger('click')
    expect(wrapper.get('.disconnected').classes()).toContain('aside')
    expect(wrapper.find('.reconnect [name=reconnect]').exists()).toBe(true)
  })

  it('never reconnects by itself', async () => {
    const { terminal, credential } = await mountTab({ hostId: 'a' })
    terminal.end('connection_lost', 'old')
    await flushPromises()
    expect(credential.opened).toEqual([])
  })
})
