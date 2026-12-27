import { flushPromises, mount } from '@vue/test-utils'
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

/** Mounts the list beside the layer, as the window does, over fakes. */
export async function mountHosts(layer: Component = HostWorkspaceLayer) {
  const hosts = new FakeHostService(savedHosts())
  const terminal = new FakeTerminalService()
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
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  const submit = async (selector: string) => {
    await wrapper.get(selector).trigger('submit')
    await flushPromises()
  }
  return { hosts, terminal, screen, wrapper, click, submit }
}
