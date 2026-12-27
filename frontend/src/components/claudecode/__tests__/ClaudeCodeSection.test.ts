import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeClaudeCodeService } from '../../../services/claudecode/__tests__/FakeClaudeCodeService'
import { claudeCodeServiceKey } from '../../../services/claudecode/claudeCodeService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import ClaudeCodeSection from '../ClaudeCodeSection.vue'

async function mountSection(service: FakeClaudeCodeService) {
  const clipboard = new FakeTerminalClipboard()
  const wrapper = mount(ClaudeCodeSection, {
    global: {
      plugins: [createTranslations()],
      provide: {
        [claudeCodeServiceKey as symbol]: service,
        [terminalClipboardKey as symbol]: clipboard,
      },
    },
  })
  await flushPromises()
  const click = async (name: string) => {
    await wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  const toggle = () => wrapper.get<HTMLButtonElement>('[name=claude-code-toggle]')
  return { wrapper, clipboard, click, toggle }
}

test('one button connects and then disconnects', async () => {
  const { wrapper, click, toggle } = await mountSection(new FakeClaudeCodeService())
  expect(toggle().text()).toBe('Connect to Claude Code')
  await click('claude-code-toggle')
  expect(toggle().text()).toBe('Disconnect from Claude Code')
  expect(wrapper.get('[data-status=registration]').text()).toBe('Registered in Claude Code')
  await click('claude-code-toggle')
  expect(toggle().text()).toBe('Connect to Claude Code')
})

test('shows whether an agent is connected now', async () => {
  const service = new FakeClaudeCodeService()
  const { wrapper } = await mountSection(service)
  const agent = () => wrapper.get('[data-status=agent]').text()
  expect(agent()).toBe('No agent connected')
  service.connect(true)
  await flushPromises()
  expect(agent()).toBe('Agent connected')
})

test('without claude shows the command and copies it', async () => {
  const service = new FakeClaudeCodeService({ cliFound: false })
  const { wrapper, clipboard, click, toggle } = await mountSection(service)
  expect(toggle().element.disabled).toBe(true)
  expect(wrapper.get('[data-command]').text()).toBe(service.state.manualCommand)
  await click('claude-code-copy')
  expect(await clipboard.read()).toBe(service.state.manualCommand)
})

test('a failed command shows its output', async () => {
  const service = new FakeClaudeCodeService()
  const params = { command: 'claude mcp add', output: 'already exists' }
  const cause = { code: 'claudecode.command_failed', detail: 'exit status 1', params }
  service.commandError = new Error('x', { cause })
  const { wrapper, click } = await mountSection(service)
  await click('claude-code-toggle')
  expect(wrapper.get('[role=alert]').text()).toBe('The command failed: claude mcp add')
  expect(wrapper.get('[data-output]').text()).toBe('already exists')
})

test('a missing relay is said with the places searched, and blocks connecting', async () => {
  const service = new FakeClaudeCodeService({ relayPath: '', manualCommand: '' })
  const { wrapper, toggle } = await mountSection(service)
  expect(toggle().element.disabled).toBe(true)
  expect(wrapper.text()).toContain('Searched: /usr/bin/pegasus-mcp, PATH')
})

test('another command is replaced only after the user saw it and confirmed', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old/relay' })
  const { wrapper, click, toggle } = await mountSection(service)
  expect(toggle().text()).toBe('Replace registration')
  expect(wrapper.get('[data-conflict]').text()).toContain('/old/relay')
  await click('claude-code-toggle')
  await click('claude-code-cancel')
  expect(service.calls).toEqual([])
  await click('claude-code-toggle')
  await click('claude-code-confirm')
  expect(service.calls).toEqual(['replace /old/relay'])
})

test('another scope is explained and the button does nothing', async () => {
  const service = new FakeClaudeCodeService({
    state: 'other_scope',
    foundScope: 'Managed settings',
  })
  const { wrapper, toggle } = await mountSection(service)
  expect(toggle().element.disabled).toBe(true)
  expect(wrapper.get('[data-conflict]').text()).toContain('Managed settings')
})

test('an unknown state shows the answer and the command to run by hand', async () => {
  const service = new FakeClaudeCodeService({
    state: 'unknown',
    queryCommand: 'claude mcp get pegasus',
    output: 'bad config',
  })
  const { wrapper, toggle } = await mountSection(service)
  expect(toggle().element.disabled).toBe(true)
  expect(wrapper.get('[data-query]').text()).toBe('bad config')
  expect(wrapper.get('[data-command]').text()).toBe(service.state.manualCommand)
})
