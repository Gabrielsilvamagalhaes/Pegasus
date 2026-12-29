import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../useTabStore'
import { useViewTabStore } from '../useViewTabStore'

beforeEach(() => setActivePinia(createPinia()))

const server = { name: 'web-1', address: '10.0.0.1', port: 22, user: 'root' }

test('a view opens once, and each server has one of its own', () => {
  const views = useViewTabStore()
  views.open({ kind: 'audit' })
  views.open({ kind: 'monitoring', server })
  views.open({ kind: 'monitoring', server: { ...server, user: 'deploy' } })
  views.open({ kind: 'audit' })
  expect(views.views.map(({ kind }) => kind)).toEqual(['audit', 'monitoring', 'monitoring'])
  expect(useTabStore().activeViewId).toBe('audit')
})

test('the terminal under a view stays the active tab, and comes back when it closes', () => {
  const tabs = useTabStore()
  const views = useViewTabStore()
  const tabId = tabs.adopt(new FakeTerminalService(), liveSession('a'))
  tabs.activate(tabId)
  views.open({ kind: 'approvals' })
  expect(tabs.activeTabId).toBe(tabId)
  views.close('approvals')
  expect([tabs.activeTabId, tabs.activeViewId]).toEqual([tabId, null])
})

test('closing a view behind another leaves that one in front', () => {
  const views = useViewTabStore()
  views.open({ kind: 'approvals' })
  views.open({ kind: 'audit' })
  views.close('approvals')
  expect(useTabStore().activeViewId).toBe('audit')
})

test('picking a tab or the form uncovers it', () => {
  const tabs = useTabStore()
  useViewTabStore().open({ kind: 'audit' })
  tabs.showNewConnection()
  expect(tabs.activeViewId).toBeNull()
})
