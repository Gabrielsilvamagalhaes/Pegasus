import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import type { SessionTab } from '../../../types/tabs/tab'
import { useProgramTab } from '../useProgramTab'

beforeEach(() => setActivePinia(createPinia()))

const logs = { kind: 'service-logs', name: 'nginx' } as const

function setUp(isNarrow: boolean) {
  const tabs = useTabStore()
  const terminal = new FakeTerminalService()
  tabs.activate(tabs.adopt(terminal, liveSession('s-web', { label: 'web-1' })))
  const server = tabs.tabs[0] as SessionTab
  const closed: string[] = []
  const target = Object.assign(new EventTarget(), { matchMedia: () => ({ matches: isNarrow }) })
  const source = { tab: () => server, closePanel: () => void closed.push('closed') }
  return { tabs, closed, openTab: useProgramTab(terminal, source, target as never) }
}

test.each([
  [true, ['closed']],
  [false, []],
])('shows the program in a tab of the same server (narrow window: %s)', async (isNarrow, want) => {
  const { tabs, closed, openTab } = setUp(isNarrow)
  await openTab(logs, async (beside) => `logs-beside-${beside}`)
  expect(tabs.activeTab).toMatchObject({
    ...{ sessionId: 'logs-beside-s-web', label: 'web-1', opener: 'user', program: logs },
  })
  expect(closed).toEqual(want)
})

test('a program that does not start leaves no tab', async () => {
  const { tabs, openTab } = setUp(false)
  await expect(openTab(logs, () => Promise.reject(new Error('refused')))).rejects.toThrow('refused')
  expect(tabs.tabs).toHaveLength(1)
})
