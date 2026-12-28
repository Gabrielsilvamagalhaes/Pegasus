import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeClaudeCodeService } from '../../../services/claudecode/__tests__/FakeClaudeCodeService'
import { claudeCodeServiceKey } from '../../../services/claudecode/claudeCodeService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { usePanelStore } from '../../../stores/window/usePanelStore'
import ClaudeCodeSection from '../ClaudeCodeSection.vue'

async function mountSection(service: FakeClaudeCodeService) {
  const clipboard = new FakeTerminalClipboard()
  setActivePinia(createPinia())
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

test('the row in the sidebar connects with one click', async () => {
  const service = new FakeClaudeCodeService()
  const { wrapper, click } = await mountSection(service)
  const row = () => wrapper.get('[name=open-claude-code]').text()
  expect(row()).toBe('Connect Claude Code')
  await wrapper.get('[name=open-claude-code]').trigger('click')
  expect(row()).toBe('Connecting…')
  await flushPromises()
  expect([row(), service.calls, usePanelStore().isClaudeCodeOpen]).toEqual([
    'Claude Code ready',
    ['register'],
    false,
  ])
  await click('open-claude-code')
  expect([service.calls, usePanelStore().isClaudeCodeOpen]).toEqual([['register'], true])
})

test('the row explains what it cannot do by itself, without changing anything', async () => {
  const service = new FakeClaudeCodeService({ cliFound: false })
  const { wrapper, click } = await mountSection(service)
  await click('open-claude-code')
  expect([service.calls, usePanelStore().isClaudeCodeOpen]).toEqual([[], true])
  expect(wrapper.get('[data-command]').text()).toBe(service.state.manualCommand)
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
  expect(wrapper.get('[name=claude-code-copy]').attributes('aria-label')).toBe('Copied')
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

function replaceFailure(code: string, params: Record<string, string>): Error {
  return new Error('x', { cause: { code, detail: 'exit status 1', params } })
}

async function confirmReplace(service: FakeClaudeCodeService) {
  const section = await mountSection(service)
  await section.click('claude-code-toggle')
  await section.click('claude-code-confirm')
  return section
}

test('a lost entry shows the command that restores it, also after checking again', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const restore = 'claude mcp add --scope user pegasus -- /old'
  service.lostEntryError = replaceFailure('claudecode.restore_failed', { restore })
  const { wrapper, clipboard, click } = await confirmReplace(service)
  expect(wrapper.get('[role=alert]').text()).toContain('could not be restored')
  await click('claude-code-check')
  expect(wrapper.get('[data-command]').text()).toBe(restore)
  await click('claude-code-copy')
  expect(await clipboard.read()).toBe(restore)
})

test('a refused replacement shows the command that replaces by hand', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const replaceBy = 'claude mcp remove --scope user pegasus && claude mcp add'
  service.commandError = replaceFailure('claudecode.not_restorable', { replaceBy })
  const { wrapper } = await confirmReplace(service)
  expect(wrapper.get('[role=alert]').text()).toContain('Nothing was removed')
  expect(wrapper.get('[data-command]').text()).toBe(replaceBy)
})

test('an unknown state after a failed removal is said, with the command to check', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const params = { check: 'claude mcp get pegasus', restore: 'claude mcp add old' }
  service.commandError = replaceFailure('claudecode.state_unknown', params)
  const { wrapper, clipboard, click } = await confirmReplace(service)
  expect(wrapper.get('[role=alert]').text()).toContain('unknown')
  expect(wrapper.text()).not.toContain('could not be restored')
  expect(wrapper.findAll('[data-command]')[0]?.text()).toBe(params.check)
  await click('claude-code-copy')
  expect(await clipboard.read()).toBe(params.check)
})

test('the command of a lost entry stays until the user dismisses it', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const restore = 'claude mcp add --scope user pegasus -- /old'
  service.lostEntryError = replaceFailure('claudecode.restore_failed', { restore })
  const { wrapper, click } = await confirmReplace(service)
  await click('claude-code-toggle')
  expect(wrapper.get('[data-command]').text()).toBe(restore)
  expect(wrapper.text()).toContain('that ran /old')
  await click('claude-code-dismiss')
  expect(wrapper.find('[data-command]').exists()).toBe(false)
})

test('a refusal explains masked or cut values, beside the command to replace by hand', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/a...b' })
  const replaceBy = 'claude mcp remove --scope user pegasus && claude mcp add'
  service.commandError = replaceFailure('claudecode.not_restorable', { replaceBy })
  const { wrapper } = await confirmReplace(service)
  expect(wrapper.get('[role=alert]').text()).toContain('hidden or cut')
  expect(wrapper.get('[data-command]').text()).toBe(replaceBy)
})

test('a lost entry after a command that took too long says what is unknown', async () => {
  const service = new FakeClaudeCodeService({ state: 'other_command', foundCommand: '/old' })
  const params = { check: 'claude mcp get pegasus', restore: 'claude mcp add old' }
  service.lostEntryError = replaceFailure('claudecode.restore_unverified', params)
  const { wrapper } = await confirmReplace(service)
  expect(wrapper.get('[role=alert]').text()).toContain('was removed')
  expect(wrapper.get('[role=alert]').text()).toContain('unknown')
  const commands = wrapper.findAll('[data-command]').map((command) => command.text())
  expect(commands).toEqual([params.check, params.restore])
})
