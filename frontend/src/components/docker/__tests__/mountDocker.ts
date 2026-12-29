import { flushPromises, mount } from '@vue/test-utils'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeDockerService } from '../../../services/docker/__tests__/FakeDockerService'
import { dockerServiceKey } from '../../../services/docker/dockerService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { terminalServiceKey } from '../../../services/terminal/terminalService'
import { FakeChatWidthStorage } from '../../../services/window/__tests__/FakeChatWidthStorage'
import { dockerWidthStorageKey } from '../../../services/window/dockerWidthStorage'
import { useDockerPanelStore } from '../../../stores/docker/useDockerPanelStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { Container } from '../../../types/docker/docker'
import DockerSection from '../DockerSection.vue'

/** Mounts the open panel with a tab of web-1, with `containers` on it. */
export async function mountDocker(containers: Container[] = [], docker = new FakeDockerService()) {
  docker.containers = containers
  const terminal = new FakeTerminalService()
  const clipboard = new FakeTerminalClipboard()
  const width = new FakeChatWidthStorage()
  const tabs = useTabStore()
  const web = liveSession('s-web', { hostId: 'b', label: 'web-1', user: 'deploy' })
  tabs.activate(tabs.adopt(terminal, web))
  useDockerPanelStore().toggle()
  const wrapper = mount(DockerSection, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: {
        [dockerServiceKey as symbol]: docker,
        [terminalServiceKey as symbol]: terminal,
        [terminalClipboardKey as symbol]: clipboard,
        [dockerWidthStorageKey as symbol]: width,
      },
    },
  })
  await flushPromises()
  const row = (name: string) => wrapper.get(`[data-container="${name}"]`)
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  const inRow = (name: string, button: string) =>
    click(`[data-container="${name}"] [name=${button}]`)
  return { wrapper, docker, terminal, clipboard, width, tabs, row, click, inRow }
}
