import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useSettingsStore } from '../../../stores/settings/useSettingsStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../../stores/tabs/useViewTabStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import SearchSection from '../SearchSection.vue'

enableAutoUnmount(afterEach)

/** The search of a window with two saved hosts and one open tab. */
async function openSearch() {
  const pinia = createPinia()
  setActivePinia(pinia)
  await useHostStore().load(new FakeHostService(savedHosts()))
  const tabId = useTabStore().adopt(
    new FakeTerminalService(),
    liveSession('one', { label: 'web-1' }),
  )
  const wrapper = mount(SearchSection, {
    attachTo: document.body,
    global: { plugins: [pinia, createTranslations()] },
  })
  await wrapper.get('[name=open-search]').trigger('click')
  await flushPromises()
  const find = async (text: string) => {
    await wrapper.get('[name=search-text]').setValue(text)
    return wrapper.findAll('[role=option]').map((option) => option.attributes('data-option'))
  }
  const pickFirst = async () => {
    await wrapper.get('[name=search-text]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
  }
  return { wrapper, tabId, find, pickFirst }
}

test('finds open tabs before saved hosts, then actions', async () => {
  const { tabId, find } = await openSearch()
  expect(await find('web')).toEqual([tabId, 'host-b'])
  expect(await find('')).toEqual([
    tabId,
    'host-a',
    'host-b',
    'new-tab',
    'add-host',
    'approvals',
    'audit',
    'chat',
    'claude-code',
    'preferences',
    'appearance',
    'shortcuts',
  ])
})

test('finds a renamed tab by its name and by its server', async () => {
  const { tabId, find } = await openSearch()
  useTabStore().rename(tabId, 'Checkout errors')
  expect(await find('checkout')).toEqual([tabId])
  expect(await find('web')).toEqual([tabId, 'host-b'])
})

test('picking a host connects to it and closes the search', async () => {
  const { wrapper, find, pickFirst } = await openSearch()
  await find('db-1')
  await pickFirst()
  expect(useHostStore().requested?.id).toBe('a')
  expect(wrapper.find('dialog').exists()).toBe(false)
})

test('picking a tab shows it', async () => {
  const { tabId, find, pickFirst } = await openSearch()
  useTabStore().showNewConnection()
  await find('web-1')
  await pickFirst()
  expect(useTabStore().activeTabId).toBe(tabId)
})

test('actions open what they name', async () => {
  const { find, pickFirst } = await openSearch()
  await find('claude')
  await pickFirst()
  expect(useSettingsStore()).toMatchObject({ isOpen: true, tab: 'agents' })
})

test('approvals and the audit log open in a tab', async () => {
  const { find, pickFirst } = await openSearch()
  await find('audit')
  await pickFirst()
  expect(useViewTabStore().views).toEqual([{ kind: 'audit', viewId: 'audit' }])
  expect(useTabStore().activeViewId).toBe('audit')
})

test('the chat opens from the search, ready to write in', async () => {
  const { find, pickFirst } = await openSearch()
  await find('chat')
  await pickFirst()
  expect(useChatPanelStore()).toMatchObject({ isOpen: true, isFieldWanted: true })
})

test('says so when nothing has the name', async () => {
  const { wrapper, find } = await openSearch()
  expect(await find('nothing like it')).toEqual([])
  expect(wrapper.text()).toContain('Nothing has this name.')
})
