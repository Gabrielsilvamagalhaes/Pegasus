import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeWindowCloseService } from '../../../services/tabs/__tests__/FakeWindowCloseService'
import { windowCloseServiceKey } from '../../../services/tabs/windowCloseService'
import { FakeFontSizeStorage } from '../../../services/terminal/__tests__/FakeFontSizeStorage'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { fontSizeStorageKey } from '../../../services/terminal/fontSizeStorage'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { terminalScreenKey } from '../../../services/terminal/terminalScreen'
import { terminalServiceKey } from '../../../services/terminal/terminalService'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import TabBar from '../TabBar.vue'
import type { TabExtension } from '../tabExtensions'
import { tabExtensionFakes } from './tabExtensionFakes'

/** What a test may swap in a mounted workspace. */
export interface WorkspaceSetup {
  translations?: ReturnType<typeof createTranslations>
  decorations?: readonly TabExtension[]
  overlays?: readonly TabExtension[]
}

/** The fakes a terminal window and its tab extensions run over, ready to provide. */
export function terminalFakes() {
  const terminal = new FakeTerminalService()
  const clipboard = new FakeTerminalClipboard()
  const fontSizes = new FakeFontSizeStorage()
  const closing = new FakeWindowCloseService()
  const screens: FakeTerminalScreen[] = []
  const openScreen = () => {
    const screen = new FakeTerminalScreen()
    screens.push(screen)
    return screen
  }
  const provide = {
    ...tabExtensionFakes(),
    [terminalServiceKey as symbol]: terminal,
    [terminalScreenKey as symbol]: openScreen,
    [terminalClipboardKey as symbol]: clipboard,
    [fontSizeStorageKey as symbol]: fontSizes,
    [windowCloseServiceKey as symbol]: closing,
  }
  return { terminal, clipboard, fontSizes, closing, screens, provide }
}

/** Mounts the tab bar above the workspace, as the window does, over fakes. */
export async function mountWorkspace(setup: WorkspaceSetup = {}) {
  const fakes = terminalFakes()
  const { decorations, overlays, translations = createTranslations() } = setup
  const window = defineComponent(() => () => [
    h(TabBar, { decorations }),
    h(TerminalWorkspace, { overlays }),
  ])
  const global = { plugins: [createPinia(), translations], provide: fakes.provide }
  const wrapper = mount(window, { global, attachTo: document.body })
  await flushPromises()
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  return { ...fakes, wrapper, click }
}

/** Fills the connection form in and submits it. */
export async function submitLogin(wrapper: VueWrapper): Promise<void> {
  await wrapper.get('[name=address]').setValue('203.0.113.7')
  await wrapper.get('[name=port]').setValue('2222')
  await wrapper.get('[name=user]').setValue('deploy')
  await wrapper.get('[name=password]').setValue('s3cret')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
}
