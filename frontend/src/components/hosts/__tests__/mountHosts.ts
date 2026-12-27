import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { type Component, defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { hostServiceKey } from '../../../services/hosts/hostService'
import { FakeTerminalScreen } from '../../../services/terminal/__tests__/FakeTerminalScreen'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { terminalScreenKey } from '../../../services/terminal/terminalScreen'
import { terminalServiceKey } from '../../../services/terminal/terminalService'
import HostList from '../HostList.vue'
import HostWorkspaceLayer from '../HostWorkspaceLayer.vue'

/** The fakes behind a mounted window, and how to drive it. */
export interface MountedHosts {
  hosts: FakeHostService
  terminal: FakeTerminalService
  screen: FakeTerminalScreen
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

/** Mounts the list beside the layer, as the window does, over fakes. */
export async function mountHosts(
  terminal: FakeTerminalService = new FakeTerminalService(),
  layer: Component = HostWorkspaceLayer,
): Promise<MountedHosts> {
  const hosts = new FakeHostService(savedHosts())
  const screen = new FakeTerminalScreen()
  const window = defineComponent(() => () => [h(HostList), h(layer)])
  const wrapper = mount(window, {
    global: {
      plugins: [createPinia(), createTranslations()],
      provide: {
        [hostServiceKey as symbol]: hosts,
        [terminalServiceKey as symbol]: terminal,
        [terminalScreenKey as symbol]: () => screen,
      },
    },
  })
  await flushPromises()
  return { hosts, terminal, screen, wrapper, ...driverOf(wrapper) }
}
