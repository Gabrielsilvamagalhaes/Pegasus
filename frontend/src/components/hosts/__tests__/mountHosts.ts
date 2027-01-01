import { enableAutoUnmount, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach } from 'vitest'
import { type Component, defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeCredentialService } from '../../../services/credentials/__tests__/FakeCredentialService'
import { credentialServiceKey } from '../../../services/credentials/credentialService'
import { FakeLastConnectionService } from '../../../services/hostcards/__tests__/FakeLastConnectionService'
import { lastConnectionServiceKey } from '../../../services/hostcards/lastConnectionService'
import { FakeHostImportService } from '../../../services/hostimport/__tests__/FakeHostImportService'
import { hostImportServiceKey } from '../../../services/hostimport/hostImportService'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { hostServiceKey } from '../../../services/hosts/hostService'
import type { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import type { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { terminalServiceKey } from '../../../services/terminal/terminalService'
import CredentialLayer from '../../credentials/CredentialLayer.vue'
import CredentialNotice from '../../credentials/CredentialNotice.vue'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import HostList from '../HostList.vue'
import HostWorkspaceLayer from '../HostWorkspaceLayer.vue'
import { hostSectionFakes } from './hostSectionFakes'

// A window left from another test would keep the focus and hear the gestures.
enableAutoUnmount(afterEach)

/** The fakes behind a mounted window, and how to drive it. */
export interface MountedHosts {
  hosts: FakeHostService
  imports: FakeHostImportService
  connections: FakeLastConnectionService
  credentials: FakeCredentialService
  terminal: FakeTerminalService
  screens: FakeTerminalScreen[]
  wrapper: VueWrapper
  click(selector: string): Promise<void>
  submit(selector: string): Promise<void>
}

function driverOf(wrapper: VueWrapper): Pick<MountedHosts, 'click' | 'submit'> {
  const trigger = async (selector: string, event: string) => {
    await wrapper.get(selector).trigger(event)
    await flushPromises()
  }
  return {
    click: (selector) => trigger(selector, 'click'),
    submit: (selector) => trigger(selector, 'submit'),
  }
}

/**
 * Mounts the list beside the layer and the credential prompt, over fakes.
 * `terminals` adds the tab bar and the workspace, as the window has them.
 */
export async function mountHosts(
  service?: FakeTerminalService,
  layer: Component = HostWorkspaceLayer,
  terminals = false,
  translations = createTranslations(),
  hosts = new FakeHostService(savedHosts()),
): Promise<MountedHosts> {
  const imports = new FakeHostImportService()
  const connections = new FakeLastConnectionService()
  const credentials = new FakeCredentialService()
  const fakes = terminalFakes()
  const terminal = service ?? fakes.terminal
  const below = terminals ? [TabBar, TerminalWorkspace] : []
  const parts = [HostList, layer, ...below, CredentialLayer, CredentialNotice]
  const window = defineComponent(() => () => parts.map((part) => h(part)))
  const provide = {
    ...fakes.provide,
    ...hostSectionFakes(),
    [hostServiceKey as symbol]: hosts,
    [hostImportServiceKey as symbol]: imports,
    [lastConnectionServiceKey as symbol]: connections,
    [credentialServiceKey as symbol]: credentials,
    [terminalServiceKey as symbol]: terminal,
  }
  const global = { plugins: [createPinia(), translations], provide }
  const wrapper = mount(window, { global, attachTo: document.body })
  await flushPromises()
  return {
    hosts,
    imports,
    connections,
    credentials,
    terminal,
    screens: fakes.screens,
    wrapper,
    ...driverOf(wrapper),
  }
}
