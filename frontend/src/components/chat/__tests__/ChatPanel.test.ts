import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { approvalRequest } from '../../../services/approval/__tests__/FakeApprovalService'
import { chatItem, chatSnapshot } from '../../../services/chat/__tests__/FakeChatService'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { userControl } from '../../../services/takeover/__tests__/FakeTakeoverService'
import { useTabAccessStore } from '../../../stores/share/useTabAccessStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import { chatServices, mountChat, openTabs } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

describe('the way to the first message', () => {
  it('connects Claude Code with one click', async () => {
    const services = chatServices()
    services.claudeCode.state.state = 'not_registered'
    const { wrapper } = await mountChat(services)
    expect(wrapper.find('[name=chat-message]').exists()).toBe(false)
    await wrapper.get('[name=connect-chat]').trigger('click')
    expect(wrapper.text()).toContain('Connecting…')
    await flushPromises()
    expect(services.claudeCode.calls).toEqual(['register'])
    expect(wrapper.find('[name=chat-message]').exists()).toBe(true)
  })

  it('says why connecting failed', async () => {
    const services = chatServices()
    services.claudeCode.state.state = 'not_registered'
    services.claudeCode.commandError = new Error('no', {
      cause: { code: 'claudecode.timed_out', detail: '', params: { command: 'claude mcp add' } },
    })
    const { wrapper } = await mountChat(services)
    await wrapper.get('[name=connect-chat]').trigger('click')
    await flushPromises()
    expect(wrapper.get('.failure').text()).toContain('claude mcp add')
  })

  it('shows the command to run where Claude Code is, and looks again', async () => {
    const services = chatServices()
    services.claudeCode.state.cliFound = false
    const { wrapper } = await mountChat(services)
    expect(wrapper.text()).toContain('claude mcp add')
    services.claudeCode.state.cliFound = true
    await wrapper.get('[name=check-chat]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[name=chat-message]').exists()).toBe(true)
  })

  it('leaves signing in to Claude Code', async () => {
    const services = chatServices()
    services.chat.signedIn = 'signed_out'
    const { wrapper } = await mountChat(services)
    expect(wrapper.text()).toContain('Sign in to Claude Code first')
    expect(wrapper.get('[data-command]').text()).toBe('claude')
  })

  it('names the relay that is missing', async () => {
    const services = chatServices()
    services.claudeCode.state.relayPath = ''
    const { wrapper } = await mountChat(services)
    expect(wrapper.text()).toContain('/usr/bin/pegasus-mcp, PATH')
  })
})

describe('a chat', () => {
  it('sends the text with the host of the tab in front, and shows the answer', async () => {
    openTabs()
    const { wrapper, field, write, chat } = await mountChat()
    await write('Is it **full**?')
    const place = { hostId: 'b', directory: '', sessionId: 's-web' }
    expect(chat.sent).toMatchObject([{ text: 'Is it **full**?', ...place }])
    expect(field().element.value).toBe('')
    expect(wrapper.text()).toContain('Working…')
    chat.change({}, [chatItem({ position: 1, state: 'running', text: 'It is **fu' })])
    chat.change({ growth: { position: 1, text: 'll**.' } })
    chat.change({ turn: 'idle' })
    await flushPromises()
    expect(wrapper.get('.user').text()).toBe('Is it **full**?')
    expect(wrapper.get('.agent strong').text()).toBe('full')
    expect(wrapper.text()).not.toContain('Working…')
  })

  it('shows what each command came to and leads to its terminal', async () => {
    const { tabs, db } = openTabs()
    const services = chatServices()
    const command = { kind: 'command', tool: 'run_command', sessionId: 's-db' } as const
    services.chat.chat = chatSnapshot({
      items: [
        chatItem({ ...command, text: 'df', exitCode: 0 }),
        chatItem({ ...command, position: 1, text: 'systemctl is-active web', exitCode: 3 }),
        chatItem({ ...command, position: 2, text: 'rm x', state: 'denied', sessionId: 'gone' }),
        chatItem({ position: 3, kind: 'tool', tool: 'upload_file', text: '/srv/a' }),
        chatItem({ position: 4, kind: 'tool', tool: 'dance', state: 'failed' }),
        chatItem({ position: 5, kind: 'tool', tool: 'read_skill_file', text: 'disk/a.md' }),
      ],
    })
    const { wrapper } = await mountChat(services)
    const rows = wrapper.findAll<HTMLButtonElement>('[name=show-command]')
    expect(rows.map((row) => row.text())).toEqual([
      'df',
      'systemctl is-active webExit code 3',
      'rm xDenied',
    ])
    expect(rows.map((row) => row.element.disabled)).toEqual([false, false, true])
    expect(wrapper.text()).toContain('Copies a file to /srv/a')
    expect(wrapper.text()).toContain('Reads disk/a.md from your skills')
    expect(wrapper.text()).toContain('Uses dance (Did not run)')
    await rows[1]?.trigger('click')
    expect(tabs.activeTabId).toBe(db)
  })

  it('leads to a request and cannot answer it', async () => {
    const { tabs, web, db } = openTabs()
    const { wrapper, write, chat, approvals } = await mountChat()
    await write('Fix it.')
    const command = { position: 1, kind: 'command', state: 'running', tool: 'run_command' } as const
    chat.change({}, [chatItem({ ...command, text: 'truncate x', sessionId: 's-db' })])
    approvals.ask(approvalRequest('truncate x', { sessionId: 's-db' }))
    await flushPromises()
    expect(wrapper.find('[name=show-command]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Waits for your approvaltruncate x')
    expect(tabs.activeTabId).toBe(web)
    const show = wrapper.get<HTMLButtonElement>('[name=show-request]')
    show.element.focus()
    await show.trigger('click')
    await flushPromises()
    expect(tabs.activeTabId).toBe(db)
    expect(document.activeElement).toBe(show.element)
    expect(approvals.answers).toEqual([])
  })

  it('says what an approval does to a terminal the user has', async () => {
    openTabs()
    const { wrapper, write, chat, approvals, takeover } = await mountChat()
    await write('Fix it.')
    const command = { kind: 'command', state: 'running', sessionId: 's-web' } as const
    chat.change({}, [chatItem({ ...command, position: 1, text: 'ls', tool: 'run_command' })])
    approvals.ask(approvalRequest('ls', { sessionId: 's-web', returnsTerminal: true }))
    await flushPromises()
    expect(wrapper.text()).toContain('If you approve, the agent goes on in it')
    takeover.change(userControl({ sessionId: 's-web', blocked: 'command_running' }))
    await flushPromises()
    expect(wrapper.text()).toContain('A command still runs in this terminal')
  })

  it('says why an answer ended early and tries again', async () => {
    const { wrapper, write, chat } = await mountChat()
    await write('Is it full?')
    const failure = { kind: 'limit_reached', detail: 'Resets at 3pm' } as const
    chat.change({ turn: 'idle', failure })
    await flushPromises()
    expect(wrapper.text()).toContain('Resets at 3pm')
    await wrapper.get('[name=retry]').trigger('click')
    await flushPromises()
    expect(chat.sent.map(({ text }) => text)).toEqual(['Is it full?', 'Is it full?'])
    chat.change({ turn: 'idle', failure: { kind: 'stopped', detail: '' } })
    await flushPromises()
    expect(wrapper.text()).toContain('You stopped this answer.')
    expect(wrapper.find('[name=retry]').exists()).toBe(false)
  })

  it('does not try again in a tab that the user made private meanwhile', async () => {
    openTabs()
    const { wrapper, write, chat } = await mountChat()
    await write('Is it full?')
    chat.change({ turn: 'idle', failure: { kind: 'limit_reached', detail: '' } })
    await useTabAccessStore().setPrivate(new FakeShareService(), 's-web', true)
    await flushPromises()
    expect(wrapper.get<HTMLButtonElement>('[name=retry]').element.disabled).toBe(true)
  })

  it('begins anew when Claude Code lost it', async () => {
    const services = chatServices()
    const failure = { kind: 'forgotten', detail: '' } as const
    services.chat.chat = chatSnapshot({ failure, items: [chatItem({ text: 'Old.' })] })
    const { wrapper } = await mountChat(services)
    await wrapper.get('[name=start-new]').trigger('click')
    await flushPromises()
    expect(services.chat.calls).toContain('startNew')
    expect(wrapper.text()).not.toContain('Old.')
  })

  it('stays as it is while the panel is closed', async () => {
    const { wrapper, field, chat } = await mountChat()
    await field().setValue('half a sent')
    await wrapper.get('[name=close-chat]').trigger('click')
    expect(wrapper.find('aside').exists()).toBe(false)
    chat.change({}, [chatItem({ text: 'Meanwhile.' })])
    useChatPanelStore().show()
    await flushPromises()
    expect(field().element.value).toBe('half a sent')
    expect(document.activeElement).toBe(field().element)
    expect(wrapper.text()).toContain('Meanwhile.')
  })
})
