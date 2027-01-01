import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeApprovalService } from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { FakeChatOutcomeService } from '../../../services/chatoutcome/__tests__/FakeChatOutcomeService'
import { chatOutcomeServiceKey } from '../../../services/chatoutcome/chatOutcomeService'
import { FakeClaudeCodeService } from '../../../services/claudecode/__tests__/FakeClaudeCodeService'
import { claudeCodeServiceKey } from '../../../services/claudecode/claudeCodeService'
import { FakeFileIconStorage } from '../../../services/files/__tests__/FakeFileIcons'
import { fileIconStorageKey } from '../../../services/files/icons/fileIconStorage'
import { FakeFontStorage } from '../../../services/fonts/__tests__/FakeFontStorage'
import { fontStorageKey } from '../../../services/fonts/fontStorage'
import { FakeLastTabsStorage } from '../../../services/lasttabs/__tests__/FakeLastTabsStorage'
import { lastTabsStorageKey } from '../../../services/lasttabs/lastTabsStorage'
import { FakeOpeningStorage } from '../../../services/opening/__tests__/FakeOpening'
import { openingStorageKey } from '../../../services/opening/openingStorage'
import { FakeAutoReconnectStorage } from '../../../services/reconnect/__tests__/FakeAutoReconnectStorage'
import { autoReconnectStorageKey } from '../../../services/reconnect/autoReconnectStorage'
import { FakeServerAlertService } from '../../../services/serveralert/__tests__/FakeServerAlertService'
import { serverAlertServiceKey } from '../../../services/serveralert/serverAlertService'
import { FakeShortcutStorage } from '../../../services/shortcuts/__tests__/FakeShortcutStorage'
import { shortcutStorageKey } from '../../../services/shortcuts/shortcutStorage'
import { FakeFontSizeStorage } from '../../../services/terminal/__tests__/FakeFontSizeStorage'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalPreferencesStorage } from '../../../services/terminal/__tests__/FakeTerminalPreferencesStorage'
import { fontSizeStorageKey } from '../../../services/terminal/fontSizeStorage'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { terminalPreferencesStorageKey } from '../../../services/terminal/terminalPreferencesStorage'
import { FakeThemeStorage } from '../../../services/themes/__tests__/FakeThemeStorage'
import { themeStorageKey } from '../../../services/themes/themeStorage'
import {
  FakeUpdateService,
  versionNews,
} from '../../../services/update/__tests__/FakeUpdateService'
import { updateServiceKey } from '../../../services/update/updateService'
import type { SettingsTab } from '../../../stores/settings/useSettingsStore'
import { useUpdateStore } from '../../../stores/update/useUpdateStore'
import SettingsLayer from '../SettingsLayer.vue'
import SettingsRow from '../SettingsRow.vue'

beforeEach(() => setActivePinia(createPinia()))
enableAutoUnmount(afterEach)

function mountSettings() {
  const approvals = new FakeApprovalService()
  const serverAlerts = new FakeServerAlertService()
  const chatOutcomes = new FakeChatOutcomeService()
  const updates = new FakeUpdateService()
  const claudeCode = new FakeClaudeCodeService()
  const lastTabs = new FakeLastTabsStorage()
  const preferences = new FakeTerminalPreferencesStorage()
  const reconnecting = new FakeAutoReconnectStorage()
  const wrapper = mount(
    { components: { SettingsRow, SettingsLayer }, template: '<SettingsRow /><SettingsLayer />' },
    {
      attachTo: document.body,
      global: {
        plugins: [createTranslations()],
        provide: {
          [approvalServiceKey as symbol]: approvals,
          [serverAlertServiceKey as symbol]: serverAlerts,
          [chatOutcomeServiceKey as symbol]: chatOutcomes,
          [updateServiceKey as symbol]: updates,
          [claudeCodeServiceKey as symbol]: claudeCode,
          [terminalClipboardKey as symbol]: new FakeTerminalClipboard(),
          [terminalPreferencesStorageKey as symbol]: preferences,
          [autoReconnectStorageKey as symbol]: reconnecting,
          [fontSizeStorageKey as symbol]: new FakeFontSizeStorage(),
          [lastTabsStorageKey as symbol]: lastTabs,
          [openingStorageKey as symbol]: new FakeOpeningStorage(),
          [fontStorageKey as symbol]: new FakeFontStorage(),
          [themeStorageKey as symbol]: new FakeThemeStorage(),
          [fileIconStorageKey as symbol]: new FakeFileIconStorage(),
          [shortcutStorageKey as symbol]: new FakeShortcutStorage(),
        },
      },
    },
  )
  const click = async (name: string) => {
    await wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  const open = async (tab: SettingsTab) => {
    await click('open-settings')
    await click(`settings-${tab}`)
  }
  return {
    approvals,
    serverAlerts,
    chatOutcomes,
    lastTabs,
    updates,
    claudeCode,
    preferences,
    reconnecting,
    wrapper,
    click,
    open,
  }
}

test('the row in the sidebar tells of Claude Code and opens the settings', async () => {
  const { wrapper, claudeCode, click } = mountSettings()
  await flushPromises()
  expect(wrapper.get('[name=open-settings]').text()).toContain('Not set up')
  claudeCode.connect(true)
  await flushPromises()
  expect(wrapper.get('[name=open-settings]').text()).toContain('Connected')
  await click('open-settings')
  expect(wrapper.find('[name=claude-code-toggle]').exists()).toBe(true)
  await click('close-settings')
  expect(wrapper.find('[role=tabpanel]').exists()).toBe(false)
})

test('the arrow keys go through the tabs and take the focus along', async () => {
  const { wrapper, click } = mountSettings()
  await click('open-settings')
  const focused = () => document.activeElement?.getAttribute('name')
  expect(focused()).toBe('settings-agents')
  await wrapper.get('[role=tablist]').trigger('keydown', { key: 'ArrowRight' })
  expect(focused()).toBe('settings-preferences')
  await wrapper.get('[role=tablist]').trigger('keydown', { key: 'ArrowLeft' })
  await wrapper.get('[role=tablist]').trigger('keydown', { key: 'ArrowLeft' })
  expect(focused()).toBe('settings-shortcuts')
  expect(wrapper.find('[name=find-shortcut]').exists()).toBe(true)
})

test('a theme that is being edited is still there after a look at another tab', async () => {
  const { wrapper, click, open } = mountSettings()
  await open('appearance')
  await click('edit-theme')
  await click('settings-shortcuts')
  await click('settings-appearance')
  expect(wrapper.find('[name=save-theme]').exists()).toBe(true)
})

test('keeps what is chosen for the terminal at once', async () => {
  const { wrapper, preferences, click, open } = mountSettings()
  await open('preferences')
  await click('cursor-underline')
  await wrapper.get('[name=copy-selection]').setValue(true)
  expect(preferences.saved).toMatchObject({ cursorShape: 'underline', copiesSelection: true })
  expect(wrapper.get('[name=cursor-underline]').attributes('aria-pressed')).toBe('true')
  const size = () => wrapper.get('[data-field=font-size]').text()
  const before = size()
  await click('font-larger')
  expect(size()).not.toBe(before)
})

test('turns the notices of approvals off', async () => {
  const { wrapper, approvals, open } = mountSettings()
  await open('preferences')
  await wrapper.get('[name=approval-notices]').setValue(false)
  await flushPromises()
  expect(approvals.hasNotices).toBe(false)
  expect(wrapper.get<HTMLInputElement>('[name=approval-notices]').element.checked).toBe(false)
})

test('turns the notices of server alerts off, and no others', async () => {
  const { wrapper, approvals, serverAlerts, open } = mountSettings()
  await open('preferences')
  await wrapper.get('[name=server-alert-notices]').setValue(false)
  await flushPromises()
  expect([serverAlerts.hasNotices, approvals.hasNotices]).toEqual([false, true])
})

test('turns the notices of a finished agent off, and no others', async () => {
  const { wrapper, chatOutcomes, serverAlerts, open } = mountSettings()
  await open('preferences')
  await wrapper.get('[name=chat-notices]').setValue(false)
  await flushPromises()
  expect([chatOutcomes.hasNotices, serverAlerts.hasNotices]).toEqual([false, true])
})

test('looks for a new version when asked', async () => {
  const { wrapper, updates, click, open } = mountSettings()
  await open('preferences')
  expect(wrapper.get('[role=tabpanel]').text()).toContain('has not looked for a new version yet')
  await click('check-update')
  updates.become({ phase: 'checking' })
  await flushPromises()
  expect(wrapper.get('[name=check-update]').attributes('disabled')).toBeDefined()
  updates.become({ phase: 'idle', checked: true })
  await flushPromises()
  expect(wrapper.get('[role=tabpanel]').text()).toContain('There is no newer version.')
  expect(updates.calls).toEqual(['check'])
})

test('Updates leads to what is new in the version that runs', async () => {
  const { wrapper, updates, click, open } = mountSettings()
  await open('preferences')
  expect(wrapper.find('[name=read-news]').exists()).toBe(false)
  updates.become({ news: [versionNews('0.1.0', 'new: Themes')] })
  await flushPromises()
  await click('read-news')
  expect(useUpdateStore().isReading).toBe(true)
})

test('the switch for updates shows what is saved', async () => {
  const { wrapper, updates, open } = mountSettings()
  await open('preferences')
  const box = wrapper.get<HTMLInputElement>('[name=automatic-update-checks]')
  updates.failures.setAutomatic = new Error('disk full')
  await box.setValue(false)
  await flushPromises()
  expect(box.element.checked).toBe(true)
  expect(wrapper.find('[role=alert]').exists()).toBe(true)
  updates.failures = {}
  await box.setValue(false)
  await flushPromises()
  expect(box.element.checked).toBe(false)
})

test('turns reconnecting by itself off', async () => {
  const { wrapper, reconnecting, open } = mountSettings()
  await open('preferences')
  const choice = wrapper.get<HTMLInputElement>('[name=auto-reconnect]')
  expect(choice.element.checked).toBe(true)
  await choice.setValue(false)
  expect(reconnecting.load()).toBe(false)
})

test('the tabs of the last time come back until the user turns it off', async () => {
  const { wrapper, lastTabs, open } = mountSettings()
  await open('preferences')
  const box = wrapper.get<HTMLInputElement>('[name=reopen-tabs]')
  expect(box.element.checked).toBe(true)
  await box.setValue(false)
  await flushPromises()
  expect([box.element.checked, lastTabs.on]).toEqual([false, false])
})
