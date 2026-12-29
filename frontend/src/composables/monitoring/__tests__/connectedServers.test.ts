import { expect, test } from 'vitest'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import type { SessionTab } from '../../../types/tabs/tab'
import { connectedServers } from '../connectedServers'

function tab(id: string, over: Partial<SessionTab> = {}): SessionTab {
  return { ...liveSession(id), tabId: id, endReason: null, ...over }
}

test('each server counts once, with the name of its first tab', () => {
  const tabs = [tab('a', { label: 'web-1' }), tab('b'), tab('c', { user: 'deploy' })]
  expect(connectedServers(tabs)).toEqual([
    { name: 'web-1', address: '10.0.0.1', port: 22, user: 'root' },
    { name: 'deploy@10.0.0.1:22', address: '10.0.0.1', port: 22, user: 'deploy' },
  ])
})

test('a tab whose session ended has no server to read', () => {
  expect(connectedServers([tab('a', { endReason: 'exited' })])).toEqual([])
})
