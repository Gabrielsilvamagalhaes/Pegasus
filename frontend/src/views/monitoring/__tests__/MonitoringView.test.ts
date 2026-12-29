import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { mountActivity } from '../../../components/activity/__tests__/mountActivity'
import {
  monitoringError,
  serverReading,
  serverRegion,
} from '../../../services/monitoring/__tests__/FakeMonitoringService'

enableAutoUnmount(afterEach)

const db = 'monitor-root@10.0.0.2:22'

test('says what the server runs, has and uses', async () => {
  const { wrapper, monitoring, open } = await mountActivity()
  await open(db)
  expect(monitoring.asked).toEqual(['b'])
  expect(wrapper.get('h1').text()).toBe('db-1')
  const text = wrapper.get('.view-layer').text()
  expect(text).toContain('Ubuntu 24.04, kernel 6.8.0, x86_64. Up 2 days.')
  expect(text).toContain('4.0 GB of 16.0 GB')
  expect(wrapper.get('[data-filesystem="/"]').text()).toContain('40.0 GB of 100.0 GB')
})

test('says where the server is hosted', async () => {
  const { wrapper, monitoring, open } = await mountActivity()
  monitoring.region = serverRegion({ country: 'BR', isEstimate: true })
  await open(db)
  expect(wrapper.get('.view-layer header').text()).toContain('Brazil, estimated from its IP')
})

test('a filesystem that is almost full says so', async () => {
  const { wrapper, monitoring, open } = await mountActivity()
  const [root] = serverReading().filesystems
  if (!root) throw new Error('the fixture has no filesystem; expected one')
  monitoring.answer = serverReading({ filesystems: [{ ...root, used: 95, free: 5 }] })
  await open(db)
  expect(wrapper.get('[data-filesystem="/"]').text()).toContain('95%, almost full')
})

test('storage that cannot be read leaves the rest', async () => {
  const { wrapper, monitoring, open } = await mountActivity()
  monitoring.answer = serverReading({ filesystems: [], storageFailure: 'df: not found' })
  await open(db)
  expect(wrapper.get('.view-layer').text()).toContain('The server answered: df: not found')
  expect(wrapper.get('.view-layer').text()).toContain('4.0 GB of 16.0 GB')
})

test('the numbers stay when the session ends, with the way to its terminal', async () => {
  const { wrapper, terminal, tabs, click, open } = await mountActivity()
  await open(db)
  terminal.end('exited', 'b')
  await flushPromises()
  expect(wrapper.get('[role=status]').text()).toContain('Not connected to db-1')
  expect(wrapper.find('[data-filesystem="/"]').exists()).toBe(true)
  await click('[name=show-ended-tab]')
  expect(tabs.activeTab?.sessionId).toBe('b')
})

test('says why a server without Linux shows nothing', async () => {
  const { wrapper, monitoring, open } = await mountActivity()
  monitoring.error = monitoringError('not_linux', { said: 'FreeBSD' })
  await open(db)
  expect(wrapper.get('[role=status]').text()).toContain('This one runs FreeBSD.')
})
