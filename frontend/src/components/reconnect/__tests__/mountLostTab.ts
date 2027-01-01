import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeAutoReconnectStorage } from '../../../services/reconnect/__tests__/FakeAutoReconnectStorage'
import { FakeNetworkStatus } from '../../../services/reconnect/__tests__/FakeNetworkStatus'
import { FakeReconnectService } from '../../../services/reconnect/__tests__/FakeReconnectService'
import { autoReconnectStorageKey } from '../../../services/reconnect/autoReconnectStorage'
import { networkStatusKey } from '../../../services/reconnect/networkStatus'
import { reconnectServiceKey } from '../../../services/reconnect/reconnectService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { LiveSession } from '../../../types/terminal/terminal'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import DisconnectedMark from '../DisconnectedMark.vue'
import ReconnectOverlay from '../ReconnectOverlay.vue'

/**
 * A window that reconnects by itself, with one tab of web-1. The clock has to be a fake.
 *
 * @example const { lose, strip } = await mountLostTab(); await lose()
 */
export async function mountLostTab(over: Partial<LiveSession> = {}) {
  const fakes = terminalFakes()
  const reconnects = new FakeReconnectService()
  const network = new FakeNetworkStatus()
  const pinia = createPinia()
  setActivePinia(pinia)
  const window = defineComponent(() => () => [
    h(TabBar, { decorations: [DisconnectedMark] }),
    h(TerminalWorkspace, { overlays: [ReconnectOverlay] }),
  ])
  const provide = {
    ...fakes.provide,
    [reconnectServiceKey as symbol]: reconnects,
    [networkStatusKey as symbol]: network,
    [autoReconnectStorageKey as symbol]: new FakeAutoReconnectStorage(),
  }
  const global = { plugins: [pinia, createTranslations()], provide }
  const wrapper = mount(window, { global, attachTo: document.body })
  const tabs = useTabStore()
  const session = liveSession('old', { hostId: 'a', label: 'web-1', ...over })
  tabs.activate(tabs.adopt(fakes.terminal, session))
  await flushPromises()
  const lose = async (id = 'old') => {
    fakes.terminal.end('connection_lost', id)
    await flushPromises()
  }
  const click = async (name: string) => {
    await wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  const pass = async (seconds: number) => {
    await vi.advanceTimersByTimeAsync(seconds * 1000)
    await flushPromises()
  }
  const strip = () => wrapper.get('.strip').text()
  return { ...fakes, reconnects, network, wrapper, tabs, lose, click, pass, strip }
}
