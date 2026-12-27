import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeApprovalService } from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { shareServiceKey } from '../../../services/share/shareService'
import { FakeTakeoverService } from '../../../services/takeover/__tests__/FakeTakeoverService'
import { takeoverServiceKey } from '../../../services/takeover/takeoverService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { terminalFakes } from '../../tabs/__tests__/mountWorkspace'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'

/** What a test may play the backend with. */
export interface SharingSetup {
  sharing?: FakeShareService
  takeover?: FakeTakeoverService
  approvals?: FakeApprovalService
}

/**
 * The window with two tabs of the user on the host web-1, `other` and, on screen,
 * `mine`, and one that an agent opened.
 */
export async function mountSharing(setup: SharingSetup = {}) {
  const { terminal, screens, provide } = terminalFakes()
  const sharing = setup.sharing ?? new FakeShareService()
  const takeover = setup.takeover ?? new FakeTakeoverService()
  const approvals = setup.approvals ?? new FakeApprovalService()
  const pinia = createPinia()
  setActivePinia(pinia)
  const services = {
    ...provide,
    [shareServiceKey as symbol]: sharing,
    [takeoverServiceKey as symbol]: takeover,
    [approvalServiceKey as symbol]: approvals,
  }
  const wrapper = mount(
    defineComponent(() => () => [h(TabBar), h(TerminalWorkspace)]),
    {
      global: { plugins: [pinia, createTranslations()], provide: services },
      attachTo: document.body,
    },
  )
  const tabs = useTabStore()
  tabs.adopt(terminal, liveSession('other', { label: 'web-1', hostId: 'w' }))
  tabs.adopt(terminal, liveSession('agents', { label: 'web-1', hostId: 'w', opener: 'agent' }))
  const mine = tabs.adopt(terminal, liveSession('mine', { label: 'web-1', hostId: 'w' }))
  tabs.activate(mine)
  await flushPromises()
  const click = async (selector: string) => {
    await wrapper.get(selector).trigger('click')
    await flushPromises()
  }
  return { wrapper, terminal, screens, sharing, takeover, approvals, tabs, mine, click }
}

export type MountedSharing = Awaited<ReturnType<typeof mountSharing>>

/** Gives the terminal of `mine` the textarea a real one reads the keys from. */
export function useMyTerminal({ wrapper, screens }: MountedSharing): HTMLTextAreaElement {
  const input = document.createElement('textarea')
  wrapper.findAll('.screen')[2]?.element.append(input)
  input.addEventListener('keydown', ({ key }) => screens[2]?.type(key === 'Enter' ? '\r' : key))
  input.focus()
  return input
}

/** Clicks as a mouse does: the button gets the focus unless it declines it. */
export async function pressMouseOn(mounted: MountedSharing, selector: string): Promise<void> {
  const button = mounted.wrapper.get<HTMLElement>(selector).element
  const pressed = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
  if (button.dispatchEvent(pressed)) button.focus()
  button.click()
  await flushPromises()
}
