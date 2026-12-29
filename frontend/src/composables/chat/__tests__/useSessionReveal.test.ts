import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import { useSessionReveal } from '../useSessionReveal'

beforeEach(() => setActivePinia(createPinia()))
afterEach(() => vi.restoreAllMocks())

function press(): HTMLButtonElement {
  const button = document.body.appendChild(document.createElement('button'))
  button.focus()
  return button
}

function setUp(isCovering: boolean) {
  vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: isCovering } as MediaQueryList)
  const tabs = useTabStore()
  const tab = tabs.adopt(new FakeTerminalService(), liveSession('s1'))
  const panel = useChatPanelStore()
  panel.isOpen = true
  return { tabs, tab, panel, ...useSessionReveal() }
}

describe('useSessionReveal', () => {
  it('shows the tab and keeps the focus from its terminal', async () => {
    const { tabs, tab, panel, reveal } = setUp(false)
    const button = press()
    const revealing = reveal('s1')
    document.body.appendChild(document.createElement('textarea')).focus()
    await revealing
    expect(tabs.activeTabId).toBe(tab)
    expect(panel.isOpen).toBe(true)
    expect(document.activeElement).toBe(button)
  })

  it('takes the chat off the terminal it covers', async () => {
    const { panel, reveal } = setUp(true)
    await reveal('s1')
    expect(panel.isOpen).toBe(false)
  })

  it('does nothing about a session without a tab', async () => {
    const { tabs, canReveal, reveal } = setUp(false)
    expect([canReveal('s1'), canReveal('gone')]).toEqual([true, false])
    await reveal('gone')
    expect(tabs.activeTabId).toBeNull()
  })
})
