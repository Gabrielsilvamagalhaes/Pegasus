import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { queryRequest } from '../../../services/approval/__tests__/FakeApprovalService'
import {
  chatItem,
  chatSnapshot,
  FakeChatService,
} from '../../../services/chat/__tests__/FakeChatService'
import { connection } from '../../../services/database/__tests__/databaseFixtures'
import { FakeDatabaseService } from '../../../services/database/__tests__/FakeDatabaseService'
import { useDatabaseStore } from '../../../stores/database/useDatabaseStore'
import { databaseViewId } from '../../../stores/tabs/useViewTabStore'
import type { ChatItem } from '../../../types/chat/chat'
import { chatServices, mountChat, openTabs } from './mountChat'

enableAutoUnmount(afterEach)
beforeEach(() => {
  setActivePinia(createPinia())
  document.body.innerHTML = ''
})

const ofStorefront = { connectionId: 'd1', database: 'shop' }
const query = (over: Partial<ChatItem> = {}) =>
  chatItem({ kind: 'query', text: 'SELECT *\nFROM orders', rowCount: 42, ...ofStorefront, ...over })

async function mountQueries(items: ChatItem[], saved = [connection({ id: 'd1' })]) {
  const { tabs } = openTabs()
  const databases = new FakeDatabaseService(saved)
  const chat = new FakeChatService()
  chat.chat = chatSnapshot({ items: items.map((item, position) => ({ ...item, position })) })
  const mounted = await mountChat({ ...chatServices(), chat, databases })
  return { ...mounted, tabs, databases }
}

test('says what the agent looked up, and how each query ended', async () => {
  const tool = { kind: 'tool', ...ofStorefront } as const
  const { wrapper } = await mountQueries([
    chatItem({ ...tool, tool: 'list_tables' }),
    chatItem({ ...tool, tool: 'describe_table', text: 'orders' }),
    chatItem({ ...tool, tool: 'list_tables', connectionId: 'deleted' }),
    query(),
    query({ state: 'denied', rowCount: null }),
  ])
  const text = wrapper.get('.log').text()
  expect(text).toContain('Looks up the tables of storefront')
  expect(text).toContain('Looks up the columns of orders in storefront')
  expect(text).toContain('Looks up the tables of a database')
  const rows = wrapper.findAll('[name=open-query]').map((row) => row.text())
  expect(rows).toEqual(['SELECT * FROM orders42 rows', 'SELECT * FROM ordersDenied'])
})

test('a query opens in Databases once, and does not run', async () => {
  const { wrapper, tabs, databases } = await mountQueries([query()])
  await wrapper.get('[name=open-query]').trigger('click')
  await flushPromises()
  await wrapper.get('[name=open-query]').trigger('click')
  await flushPromises()
  const { documents } = useDatabaseStore().linkOf('d1')
  expect(documents).toMatchObject([{ kind: 'query', text: query().text, database: 'shop' }])
  expect(tabs.activeViewId).toBe(databaseViewId('d1'))
  expect(databases.given('connect')).toEqual([['d1', null, false]])
  expect(databases.given('run')).toEqual([])
})

test('a query of a connection that was deleted leads nowhere', async () => {
  const { wrapper } = await mountQueries([query()], [])
  expect(wrapper.get('[name=open-query]').attributes('disabled')).toBeDefined()
})

test.each([
  ['s-db', null],
  ['', 'approvals'],
])('a query that waits in the tab "%s" leads to where it is answered', async (sessionId, view) => {
  const { wrapper, approvals, tabs } = await mountQueries([query({ state: 'running' })])
  approvals.ask(queryRequest(query().text, { sessionId }))
  await flushPromises()
  expect(wrapper.find('[name=open-query]').exists()).toBe(false)
  expect(wrapper.get('.log').text()).toContain('A query on storefront')
  await wrapper.get('[name=show-request]').trigger('click')
  await flushPromises()
  expect(tabs.activeViewId).toBe(view)
  expect(tabs.activeTab?.label).toBe(sessionId ? 'db-1' : 'web-1')
})
