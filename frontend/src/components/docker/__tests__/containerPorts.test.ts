import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { container, FakeDockerService } from '../../../services/docker/__tests__/FakeDockerService'
import {
  FakeServerPortsService,
  serverPortsError,
} from '../../../services/serverports/__tests__/FakeServerPortsService'
import { mountDocker } from './mountDocker'

beforeEach(() => setActivePinia(createPinia()))
afterEach(() => {
  document.body.innerHTML = ''
})

const published = [{ text: '127.0.0.1:3000 → 3000/tcp', address: '127.0.0.1', port: 3000 }]
const grafana = container('grafana', {
  ports: ['127.0.0.1:3000 → 3000/tcp', '53 → 53/udp'],
  published,
})
const link = '[name=open-container-port]'

const mountGrafana = (ports = new FakeServerPortsService(), over = {}) =>
  mountDocker([{ ...grafana, ...over }], new FakeDockerService(), ports)

test('the port of a container opens in the browser and closes', async () => {
  const { row, ports, links, clipboard, inRow } = await mountGrafana()
  const shown = row('grafana')
  expect(shown.get(link).text()).toBe('127.0.0.1:3000 → 3000/tcp')
  expect(shown.get(link).attributes('aria-label')).toBe('Open port 3000 of grafana in the browser')
  expect(shown.text()).toContain('53 → 53/udp')
  const release = ports.hold()
  await inRow('grafana', 'open-container-port')
  expect(shown.get('[role=status]').text()).toBe('Opening port 3000…')
  release()
  await flushPromises()
  expect(ports.asked).toEqual([['s-web', { port: 3000, address: '127.0.0.1', name: 'grafana' }]])
  expect(links.opened).toEqual(['http://localhost:3000'])
  expect(shown.get('[name=container-details]').attributes('aria-expanded')).toBe('false')
  await inRow('grafana', 'copy-port-address')
  expect(clipboard.text).toBe('localhost:3000')
  await inRow('grafana', 'close-port')
  expect(shown.find('[data-open-port]').exists()).toBe(false)
})

test('a container whose program does not answer says so', async () => {
  const ports = new FakeServerPortsService()
  ports.error = serverPortsError('no_answer', 3000)
  const { row, inRow } = await mountGrafana(ports)
  await inRow('grafana', 'open-container-port')
  const alert = row('grafana').get('[role=alert]')
  expect(alert.text()).toContain('Port 3000 does not answer.')
  expect(alert.text()).toContain('The container runs, but the program in it may still be starting.')
  await inRow('grafana', 'dismiss-docker-failure')
  expect(row('grafana').find('[role=alert]').exists()).toBe(false)
})

test('only a container that runs has links', async () => {
  const { row } = await mountGrafana(undefined, { status: 'Up 2 days (Paused)' })
  expect(row('grafana').find(link).exists()).toBe(false)
  expect(row('grafana').get('.line').text()).toBe('Up 2 days (Paused)')
})
