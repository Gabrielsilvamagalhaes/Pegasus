import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import {
  FakeSystemdService,
  systemdError,
  systemdUnit,
} from '../../../services/systemd/__tests__/FakeSystemdService'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { mountSystemd } from './mountSystemd'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

const services = () => [
  systemdUnit('nginx', { canReload: true }),
  systemdUnit('cron', { state: 'stopped' }),
  systemdUnit('ssh', { risk: 'ssh' }),
  systemdUnit('dbus', { origin: 'system', risk: 'system' }),
  systemdUnit('shop-worker', {
    ...{ origin: 'created', state: 'failed', secondsAgo: 240, tries: 5 },
    ...{ result: 'exit-code', exitStatus: 1, lastLines: ['Error: refused', 'bye'] },
  }),
]

const noPassword = { password: '', keepPassword: false }

test('shows the failed ones first with the end of their log, and folds the system', async () => {
  const { wrapper, row, click } = await mountSystemd(services())
  expect(wrapper.findAll('.title').map((title) => title.text())).toEqual([
    'Failed1',
    'From packages2 of 3 running',
    'System1 of 1 running',
  ])
  expect(row('shop-worker').get('pre').text()).toBe('Error: refused\nbye')
  expect(row('shop-worker').get('.line').text()).toBe('Failed 4 minutes ago, after 5 tries')
  expect(row('dbus').isVisible()).toBe(false)
  await click('[name=toggle-system]')
  expect(row('dbus').isVisible()).toBe(true)
  await click('[name=toggle-system]')
  await wrapper.get('[name=service-filter]').setValue('dbus')
  expect(row('dbus').isVisible()).toBe(true)
  await wrapper.get('[name=service-filter]').setValue('nope')
  expect(wrapper.text()).toContain('No service matches the filter.')
})

test('the chips count and show one state', async () => {
  const { wrapper, click } = await mountSystemd(services())
  expect(wrapper.findAll('[name^=show-]').map((chip) => chip.text())).toEqual([
    'All 5',
    'Failed 1',
    'Running 3',
    'Stopped 1',
  ])
  await click('[name=show-stopped]')
  expect(wrapper.findAll('[data-service]').map((item) => item.attributes('data-service'))).toEqual([
    'cron',
  ])
})

test('the details say what a service is and how its last run ended', async () => {
  const { row, inRow } = await mountSystemd(services())
  await inRow('shop-worker', 'service-details')
  const facts = row('shop-worker').get('dl').text()
  expect(facts).toContain('The shop-worker service')
  expect(facts).toContain('Starts with the server')
  expect(facts).toContain('exit-code, status 1')
  await inRow('nginx', 'service-details')
  expect(row('nginx').get('dl').text()).not.toContain('Last run')
})

test('restart asks nothing, and shows what goes on and how it ended', async () => {
  const { systemd, row, inRow } = await mountSystemd(services())
  const release = systemd.hold()
  await inRow('nginx', 'restart-service')
  expect(row('nginx').get('.line').text()).toBe('Restarting…')
  expect(row('nginx').find('[name=stop-service]').exists()).toBe(false)
  release()
  await flushPromises()
  expect(systemd.changes).toEqual([{ action: 'restart', unit: 'nginx.service', ...noPassword }])
  expect(row('nginx').get('.line').text()).toBe('Running for 5 seconds')
})

test('stop asks first, with the focus on the harmless button', async () => {
  const { systemd, row, inRow, confirm } = await mountSystemd(services())
  await inRow('nginx', 'stop-service')
  expect(row('nginx').get('.question').text()).toContain('Stop nginx?')
  expect(document.activeElement?.getAttribute('name')).toBe('cancel-service')
  await inRow('nginx', 'cancel-service')
  expect(row('nginx').find('.question').exists()).toBe(false)
  await inRow('nginx', 'stop-service')
  await inRow('nginx', 'stop-service')
  expect(row('nginx').find('.question').exists()).toBe(false)
  expect(systemd.changes).toEqual([])
  await inRow('nginx', 'stop-service')
  await confirm()
  expect(systemd.changes).toMatchObject([{ action: 'stop' }])
  expect(row('nginx').find('[name=start-service]').exists()).toBe(true)
})

test.each([
  ['ssh', 'stop-service', 'Nobody can log in through SSH again'],
  ['ssh', 'restart-service', 'If its settings have a mistake, nobody can log in again.'],
  ['dbus', 'restart-service', 'The server itself needs it.'],
])('warns about %s before %s', async (name, button, warning) => {
  const { systemd, row, inRow } = await mountSystemd(services())
  await inRow(name, button)
  expect(row(name).get('.question').text()).toContain(warning)
  expect(systemd.changes).toEqual([])
})

test('asks for the password of sudo only when the server wants it, one try a time', async () => {
  const systemd = new FakeSystemdService()
  systemd.password = 's3cret'
  const { row, inRow, confirm } = await mountSystemd(services(), systemd)
  await inRow('nginx', 'restart-service')
  expect(row('nginx').get('.question').text()).toContain('Restart nginx? This needs root.')
  expect(row('nginx').text()).toContain('sudo password of deploy')
  expect(document.activeElement?.getAttribute('name')).toBe('sudo-password')
  await confirm('')
  expect(systemd.changes).toHaveLength(1)
  await confirm('typo')
  expect(row('nginx').get('.question').text()).toContain('sudo refused this password.')
  expect(row('nginx').get('.question').text()).toContain('nginx was not restarted.')
  await row('nginx').get('[name=keep-sudo-password]').setValue(true)
  await confirm('s3cret')
  expect(row('nginx').find('.question').exists()).toBe(false)
  expect(systemd.changes.map(({ password, keepPassword }) => [password, keepPassword])).toEqual([
    ['', false],
    ['typo', false],
    ['s3cret', true],
  ])
})

test('a session of no saved host offers no place for the password', async () => {
  const systemd = new FakeSystemdService()
  systemd.password = 's3cret'
  const { wrapper, inRow } = await mountSystemd(services(), systemd, '')
  await inRow('cron', 'start-service')
  expect(wrapper.find('[name=sudo-password]').exists()).toBe(true)
  expect(wrapper.find('[name=keep-sudo-password]').exists()).toBe(false)
})

test('a password that was not saved is said, although the service changed', async () => {
  const systemd = new FakeSystemdService()
  systemd.outcome = { ...systemd.outcome, keepFailure: 'sudo.storage' }
  const { wrapper, inRow, row } = await mountSystemd(services(), systemd)
  await inRow('cron', 'start-service')
  expect(wrapper.get('[role=alert]').text()).toContain('The sudo password was not saved.')
  expect(row('cron').get('.line').text()).toBe('Running for 5 seconds')
})

test('a service that fails right after its start says so until somebody looks again', async () => {
  const systemd = new FakeSystemdService()
  systemd.outcome = { aftermath: { hasFailed: true, seconds: 2 }, keepFailure: '' }
  const { inRow, row, click } = await mountSystemd(services(), systemd)
  await inRow('shop-worker', 'start-service')
  expect(row('shop-worker').get('.line').text()).toBe('Failed 2 seconds after the start')
  expect(row('shop-worker').get('[role=img]').attributes('aria-label')).toBe('Failed')
  await click('[name=refresh-services]')
  expect(row('shop-worker').get('.line').text()).toBe('Running for 5 seconds')
  await inRow('shop-worker', 'restart-service')
  systemd.outcome = { aftermath: { hasFailed: false, seconds: 0 }, keepFailure: '' }
  await inRow('shop-worker', 'restart-service')
  expect(row('shop-worker').get('.line').text()).toBe('Running for 5 seconds')
})

test('says what systemd refused until it is dismissed', async () => {
  const systemd = new FakeSystemdService()
  systemd.changeError = systemdError('refused', { message: 'bad unit file setting' })
  const { wrapper, inRow, click } = await mountSystemd(services(), systemd)
  await inRow('cron', 'start-service')
  const said = 'cron did not start. systemd says: bad unit file setting'
  expect(wrapper.get('[role=alert]').text()).toBe(said)
  await click('[name=dismiss-services-failure]')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
})

test('a user without sudo only looks, known before or after the first try', async () => {
  const systemd = new FakeSystemdService()
  systemd.changeError = systemdError('no_sudo')
  const { wrapper, inRow, row } = await mountSystemd(services(), systemd)
  const stop = () => row('nginx').get('[name=stop-service]')
  expect(stop().attributes('disabled')).toBeUndefined()
  await inRow('nginx', 'restart-service')
  expect(stop().attributes('disabled')).toBeDefined()
  expect(stop().attributes('title')).toBe('deploy may not use sudo on this server.')
  expect(wrapper.get('.denied').text()).toBe('deploy may not use sudo on this server.')
  expect(row('nginx').get('[name=follow-service-logs]').attributes('disabled')).toBeUndefined()
})

test('the menu reloads what can, and copies', async () => {
  const { wrapper, systemd, clipboard, inRow, click } = await mountSystemd(services())
  await inRow('nginx', 'service-menu')
  await click('[name=copy-service-file]')
  expect(clipboard.text).toBe('/usr/lib/systemd/system/nginx.service')
  await inRow('nginx', 'service-menu')
  await click('[name=reload-service]')
  expect(systemd.changes).toMatchObject([{ action: 'reload', unit: 'nginx.service' }])
  await inRow('cron', 'service-menu')
  expect(wrapper.find('[name=reload-service]').exists()).toBe(false)
})

test('the logs open in a tab in front, named after the service', async () => {
  const { wrapper, systemd, tabs, inRow } = await mountSystemd(services())
  await inRow('nginx', 'follow-service-logs')
  expect(tabs.activeTab).toMatchObject({
    sessionId: 'logs-of-nginx.service',
    program: { kind: 'service-logs', name: 'nginx' },
  })
  systemd.changeError = systemdError('session_ended')
  await inRow('cron', 'follow-service-logs')
  expect(wrapper.get('[role=alert]').text()).toContain('The logs of cron did not open.')
})

test('a password field that goes by itself stops the keys, and one the user closed does not', async () => {
  const systemd = new FakeSystemdService()
  systemd.password = 'right'
  const { wrapper, inRow, row } = await mountSystemd(services(), systemd)
  const entries = useSecretEntryStore()
  await inRow('nginx', 'restart-service')
  await row('nginx').get('[name=sudo-password]').trigger('keydown', { key: 'Escape' })
  await flushPromises()
  expect(wrapper.find('[name=sudo-password]').exists()).toBe(false)
  expect(entries.interrupted).toBeNull()
  await inRow('nginx', 'restart-service')
  wrapper.unmount()
  await flushPromises()
  expect(entries.interrupted?.name).toBe('nginx')
})
