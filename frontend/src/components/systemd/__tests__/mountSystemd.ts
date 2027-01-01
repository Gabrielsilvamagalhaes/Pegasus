import { flushPromises, mount } from '@vue/test-utils'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeSystemdService } from '../../../services/systemd/__tests__/FakeSystemdService'
import { systemdServiceKey } from '../../../services/systemd/systemdService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { terminalServiceKey } from '../../../services/terminal/terminalService'
import { FakeChatWidthStorage } from '../../../services/window/__tests__/FakeChatWidthStorage'
import { systemdWidthStorageKey } from '../../../services/window/systemdWidthStorage'
import { useSystemdPanelStore } from '../../../stores/systemd/useSystemdPanelStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { SystemdUnit } from '../../../types/systemd/systemd'
import SystemdSection from '../SystemdSection.vue'

/** Mounts the open panel with a tab of web-1, with `services` on it. */
export async function mountSystemd(
  services: SystemdUnit[] = [],
  systemd = new FakeSystemdService(),
  hostId = 'b',
) {
  systemd.services = services
  const terminal = new FakeTerminalService()
  const clipboard = new FakeTerminalClipboard()
  const width = new FakeChatWidthStorage()
  const tabs = useTabStore()
  const web = liveSession('s-web', { hostId, label: 'web-1', user: 'deploy' })
  tabs.activate(tabs.adopt(terminal, web))
  useSystemdPanelStore().toggle()
  const wrapper = mount(SystemdSection, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: {
        [systemdServiceKey as symbol]: systemd,
        [terminalServiceKey as symbol]: terminal,
        [terminalClipboardKey as symbol]: clipboard,
        [systemdWidthStorageKey as symbol]: width,
      },
    },
  })
  await flushPromises()
  const row = (name: string) => wrapper.get(`[data-service="${name}"]`)
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  const inRow = (name: string, button: string) => click(`[data-service="${name}"] [name=${button}]`)
  /** Sends the question under a service, as the button or Enter does. */
  const confirm = async (password?: string) => {
    if (password !== undefined) await wrapper.get('[name=sudo-password]').setValue(password)
    await wrapper.get('.question').trigger('submit')
    await flushPromises()
  }
  return { wrapper, systemd, terminal, clipboard, width, tabs, row, click, inRow, confirm }
}
