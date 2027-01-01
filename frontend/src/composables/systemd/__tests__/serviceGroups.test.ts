import { expect, test } from 'vitest'
import { systemdUnit } from '../../../services/systemd/__tests__/FakeSystemdService'
import { groupServices, serviceName } from '../serviceGroups'

const services = [
  systemdUnit('cron', { state: 'stopped' }),
  systemdUnit('nginx', { description: 'A web server' }),
  systemdUnit('ufw', { state: 'done' }),
  systemdUnit('dbus', { origin: 'system' }),
  systemdUnit('shop-api', { origin: 'created' }),
  systemdUnit('shop-worker', { origin: 'created', state: 'failed' }),
  systemdUnit('loop', { state: 'retrying' }),
]

function found(text: string, state: 'failed' | 'running' | 'stopped' | null = null) {
  return groupServices(services, { text, state }).map(({ id, shown }) => [
    id,
    ...shown.map(serviceName),
  ])
}

test('the failed ones come first, and what runs before what is stopped', () => {
  expect(found('')).toEqual([
    ['failed', 'loop', 'shop-worker'],
    ['created', 'shop-api'],
    ['package', 'nginx', 'ufw', 'cron'],
    ['system', 'dbus'],
  ])
})

test('finds by name, by what a service is and by state', () => {
  expect(found(' SHOP ')).toEqual([
    ['failed', 'shop-worker'],
    ['created', 'shop-api'],
  ])
  expect(found('web server')).toEqual([['package', 'nginx']])
  expect(found('', 'stopped')).toEqual([['package', 'cron']])
  expect(found('nothing')).toEqual([])
})

test('counts what the search leaves out too', () => {
  const [group] = groupServices(services, { text: 'nginx', state: null })
  expect(group).toMatchObject({ running: 1, all: 3 })
})
