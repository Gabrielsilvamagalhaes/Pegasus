import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useReconnect } from '../useReconnect'

function endedTab() {
  const service = new FakeTerminalService()
  const tabs = useTabStore()
  const tabId = tabs.adopt(service, liveSession('old', { hostId: 'a', label: 'db-1' }))
  service.end('connection_lost', 'old')
  const current = () => {
    const tab = tabs.tabs.find((other) => other.tabId === tabId)
    if (!tab) throw new Error(`missing tab: ${tabId}; expected it open`)
    return tab
  }
  const first = current()
  return { service, tabs, tabId, ...useReconnect(service, () => first), current }
}

describe('useReconnect', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('puts the new session in the same tab without showing it', async () => {
    const { tabs, service, reconnect, current } = endedTab()
    const other = tabs.adopt(service, liveSession('other'))
    tabs.activate(other)
    await reconnect(async () => 'new')
    expect(current()).toMatchObject({ sessionId: 'new', label: 'db-1', endReason: null })
    expect(tabs.activeTabId).toBe(other)
    expect(service.typed).toEqual([])
  })

  it('takes over the tab the backend announced first', async () => {
    const { tabs, service, reconnect } = endedTab()
    await reconnect(async () => {
      tabs.adopt(service, liveSession('new'))
      return 'new'
    })
    expect(tabs.tabs.map((tab) => tab.sessionId)).toEqual(['new'])
  })

  it('keeps why it failed and lets the user try again', async () => {
    const { reconnect, failure, connecting } = endedTab()
    await reconnect(() => Promise.reject(codedError('terminal.unreachable')))
    expect(failure.value?.code).toBe('terminal.unreachable')
    expect(connecting.value).toBe(false)
  })

  it('says nothing when the user cancelled the question', async () => {
    const { reconnect, failure } = endedTab()
    await reconnect(() => Promise.reject(codedError('credentials.cancelled')))
    expect(failure.value).toBeNull()
  })

  it('opens once however often it is asked', async () => {
    const { reconnect } = endedTab()
    let opened = 0
    const open = async () => `new-${++opened}`
    await Promise.all([reconnect(open), reconnect(open)])
    expect(opened).toBe(1)
  })

  it('ends the new session when its tab was closed meanwhile', async () => {
    const { tabs, tabId, service, reconnect } = endedTab()
    await reconnect(async () => {
      await tabs.close(service, tabId)
      return 'new'
    })
    expect(tabs.tabs).toEqual([])
    expect(service.closed).toContain('new')
  })

  it('closes the announced tab too when the old one was closed', async () => {
    const { tabs, tabId, service, reconnect } = endedTab()
    await reconnect(async () => {
      await tabs.close(service, tabId)
      tabs.adopt(service, liveSession('new'))
      return 'new'
    })
    expect(tabs.tabs).toEqual([])
    expect(service.closed).toContain('new')
  })
})
