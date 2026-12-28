import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, expect, test, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { FakeSudoService } from '../../../services/sudo/__tests__/FakeSudoService'
import { sudoServiceKey } from '../../../services/sudo/sudoService'
import {
  FakeTakeoverService,
  userControl,
} from '../../../services/takeover/__tests__/FakeTakeoverService'
import { takeoverServiceKey } from '../../../services/takeover/takeoverService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { SudoPromptState } from '../../../types/sudo/sudoPrompt'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'

const banner = '.sudo-prompt'
const trusted = ['missing', 'rejected', 'unreadable', 'spent', 'withheld', 'not_alone'] as const
const doubtful = ['unconfirmed', 'not_approved'] as const

afterEach(() => vi.restoreAllMocks())

/** The window with a tab of the user and, on screen, the one of the agent. */
async function mountWindow() {
  const { terminal, provide } = terminalFakes()
  const pinia = createPinia()
  setActivePinia(pinia)
  const sudo = new FakeSudoService()
  const takeover = new FakeTakeoverService()
  const wrapper = mount(
    defineComponent(() => () => [h('input', { name: 'filter' }), h(TabBar), h(TerminalWorkspace)]),
    {
      global: {
        plugins: [pinia, createTranslations()],
        provide: {
          ...provide,
          [sudoServiceKey as symbol]: sudo,
          [takeoverServiceKey as symbol]: takeover,
        },
      },
      attachTo: document.body,
    },
  )
  const tabs = useTabStore()
  const mine = tabs.adopt(terminal, liveSession('mine'))
  const agents = tabs.adopt(terminal, liveSession('agents', { opener: 'agent', hostId: 'a' }))
  useHostStore().hosts = savedHosts()
  tabs.activate(agents)
  await flushPromises()
  const inputs = wrapper.findAll('.screen').map(({ element }) => {
    return element.appendChild(document.createElement('textarea'))
  })
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
  if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
  const ask = async (state: SudoPromptState, sessionId = 'agents') => {
    sudo.change({ sessionId, state })
    await flushPromises()
  }
  return { wrapper, tabs, mine, agents, ask, takeover, terminalInput: inputs[1] }
}

test('a tab that the user shares tells about sudo too, and only while they do', async () => {
  const { wrapper, tabs, mine, ask, takeover } = await mountWindow()
  tabs.activate(mine)
  await ask('ticket_left', 'mine')
  expect(wrapper.find(banner).exists()).toBe(false)
  takeover.change(userControl({ sessionId: 'mine', controller: 'agent' }))
  await flushPromises()
  await ask('ticket_left', 'mine')
  expect(wrapper.get(banner).text()).toContain('may have been before you handed it over')
  takeover.change(userControl({ sessionId: 'mine', agentGone: true }))
  await flushPromises()
  expect(wrapper.find(banner).exists()).toBe(false)
})

test.each(trusted)('a prompt of sudo itself (%s) gets the keyboard', async (state) => {
  const { wrapper, ask, terminalInput } = await mountWindow()
  await ask(state)
  expect(wrapper.get(banner).text()).toContain('sudo is waiting for your password.')
  expect(wrapper.get(banner).text()).toMatch(/Type (it|the right one) in the terminal/)
  expect(wrapper.find(`${banner} input`).exists()).toBe(false)
  expect(document.activeElement).toBe(terminalInput)
  await ask('')
  expect(wrapper.find(banner).exists()).toBe(false)
})

test.each(doubtful)('a prompt that may be a trap (%s) warns and gets nothing', async (state) => {
  const { wrapper, ask } = await mountWindow()
  await ask(state)
  expect(wrapper.get(banner).text()).toContain('Do not type your sudo password yet.')
  expect(wrapper.find('[name=edit-sudo-password]').exists()).toBe(false)
  expect(document.activeElement).toBe(document.body)
})

test('a ticket that sudo may still have is told, asks for nothing and can be put away', async () => {
  const { wrapper, ask } = await mountWindow()
  await ask('ticket_left')
  expect(wrapper.get(banner).text()).toContain('sudo may stay unlocked for a few minutes.')
  expect(wrapper.get(banner).text()).toContain('sudo -K')
  expect(wrapper.find('[name=edit-sudo-password]').exists()).toBe(false)
  expect(document.activeElement).toBe(document.body)
  await wrapper.get('[name=dismiss-sudo-ticket]').trigger('click')
  expect(wrapper.find(banner).exists()).toBe(false)
  await ask('missing')
  expect(wrapper.get(banner).text()).toContain('sudo is waiting for your password.')
  expect(wrapper.find('[name=dismiss-sudo-ticket]').exists()).toBe(false)
  await ask('ticket_left')
  expect(wrapper.find(banner).exists()).toBe(true)
})

test('a password that the shell got is told, and asks for nothing', async () => {
  const { wrapper, ask } = await mountWindow()
  await ask('misdirected')
  expect(wrapper.get(banner).text()).toContain('Your sudo password may have gone to the shell.')
  expect(wrapper.get(banner).text()).toContain('kept it in its history')
  expect(wrapper.get(banner).attributes('data-trusted')).toBe('false')
  expect(document.activeElement).toBe(document.body)
  await wrapper.get('[name=dismiss-sudo-ticket]').trigger('click')
  expect(wrapper.find(banner).exists()).toBe(false)
})

test('nobody who looks elsewhere loses the keyboard', async () => {
  const { wrapper, tabs, mine, agents, ask } = await mountWindow()
  const filter = wrapper.get<HTMLInputElement>('[name=filter]').element
  filter.focus()
  await ask('missing')
  expect(document.activeElement).toBe(filter)
  filter.blur()
  await ask('')
  tabs.activate(mine)
  await flushPromises()
  if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
  await ask('missing')
  expect(document.activeElement).toBe(document.body)
  await ask('')
  tabs.activate(agents)
  await flushPromises()
  vi.spyOn(document, 'hasFocus').mockReturnValue(false)
  await ask('missing')
  expect(document.activeElement).toBe(document.body)
})

test('a secret that is being asked for keeps the keyboard', async () => {
  const { ask } = await mountWindow()
  useSecretEntryStore().open({ id: 'q1', name: 'db-1' }, 'tab')
  await ask('missing')
  expect(document.activeElement).toBe(document.body)
})

test('a dialog over the window keeps the keyboard', async () => {
  const { ask } = await mountWindow()
  const dialog = document.body.appendChild(document.createElement('dialog'))
  dialog.setAttribute('open', '')
  await flushPromises()
  await ask('missing')
  expect(document.activeElement).toBe(document.body)
  dialog.remove()
})

test('the saved password can be corrected in the settings of the host', async () => {
  const { wrapper, ask } = await mountWindow()
  await ask('rejected')
  const button = wrapper.get('[name=edit-sudo-password]')
  expect(button.text()).toBe('Correct the saved password')
  await button.trigger('click')
  expect(useHostStore().editing?.host?.id).toBe('a')
  await ask('missing')
  expect(wrapper.get('[name=edit-sudo-password]').text()).toBe('Save it for next time')
})

test('a tab of the user shows nothing', async () => {
  const { wrapper, ask } = await mountWindow()
  await ask('missing', 'mine')
  expect(wrapper.find(banner).exists()).toBe(false)
})
