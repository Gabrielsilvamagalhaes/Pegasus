import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeCredentialService } from '../../../services/credentials/__tests__/FakeCredentialService'
import { credentialServiceKey } from '../../../services/credentials/credentialService'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { hostServiceKey } from '../../../services/hosts/hostService'
import { FakeLastTabsStorage } from '../../../services/lasttabs/__tests__/FakeLastTabsStorage'
import { lastTab } from '../../../services/lasttabs/__tests__/lastTabFixtures'
import { lastTabsStorageKey } from '../../../services/lasttabs/lastTabsStorage'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { Host } from '../../../types/hosts/host'
import type { LastTabs } from '../../../types/lasttabs/lastTab'
import type { LiveSession } from '../../../types/terminal/terminal'
import CredentialLayer from '../../credentials/CredentialLayer.vue'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import LastTabsNote from '../LastTabsNote.vue'

/** What was there when the window opens. */
export interface LastTime {
  kept: LastTabs
  hosts?: Host[]
  live?: LiveSession[]
  isOn?: boolean
  explained?: boolean
}

/** web beside db, which has the keyboard, and ci in a tab by itself. */
export const threeTabs: LastTabs = {
  tabs: [lastTab('web', { directory: '/srv' }), lastTab('db', { isPrivate: true }), lastTab('ci')],
  splits: [{ way: 'row', share: 0.3, first: 'web', second: 'db' }],
  activeTabId: 'db',
}

/** A saved host for each kept tab that had one. */
export function hostsOf({ tabs }: LastTabs): Host[] {
  return tabs
    .filter(({ hostId }) => hostId)
    .map(({ hostId, address, port, user }) => {
      return { id: hostId, name: hostId, address, port, user, tags: [] }
    })
}

/** Passes two frames, after which the tabs on screen connect. */
async function afterFrames(): Promise<void> {
  await flushPromises()
  await new Promise<void>((resolve) => {
    requestAnimationFrame(() => requestAnimationFrame(() => requestAnimationFrame(() => resolve())))
  })
  await flushPromises()
}

/** Opens the window of Pegasus on what was there the last time. */
export async function mountLastTabs(last: LastTime) {
  const { kept, hosts = hostsOf(kept), live = [], isOn = true, explained = false } = last
  const fakes = terminalFakes()
  fakes.terminal.live = live
  const credentials = new FakeCredentialService()
  const storage = Object.assign(new FakeLastTabsStorage(kept), { on: isOn, explained })
  const pinia = createPinia()
  setActivePinia(pinia)
  const parts = [LastTabsNote, TabBar, TerminalWorkspace, CredentialLayer]
  const window = defineComponent(() => () => parts.map((part) => h(part)))
  const provide = {
    ...fakes.provide,
    [credentialServiceKey as symbol]: credentials,
    [hostServiceKey as symbol]: new FakeHostService(hosts),
    [lastTabsStorageKey as symbol]: storage,
  }
  const global = { plugins: [pinia, createTranslations()], provide }
  const wrapper = mount(window, { global, attachTo: document.body })
  await afterFrames()
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  const tabs = useTabStore()
  const rows = () =>
    wrapper.findAll('.tab').map((row) => [row.get('.title').text(), row.find('.detail').text()])
  return { ...fakes, credentials, storage, wrapper, tabs, click, rows }
}
