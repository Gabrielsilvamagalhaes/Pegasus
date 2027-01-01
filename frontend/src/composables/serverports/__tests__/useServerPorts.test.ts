import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  FakeServerPortsService,
  serverPortsError,
} from '../../../services/serverports/__tests__/FakeServerPortsService'
import { FakeLinkOpener } from '../../../services/window/__tests__/FakeLinkOpener'
import type { LinkOpener } from '../../../services/window/linkOpener'
import { useServerPorts } from '../useServerPorts'

const grafana = { port: 3000, address: '127.0.0.1', name: 'grafana' }

async function follow(links: LinkOpener = new FakeLinkOpener()) {
  const service = new FakeServerPortsService()
  const scope = effectScope()
  const ports = scope.run(() => useServerPorts(service, links, () => 's-web'))
  if (!ports) throw new Error('missing ports; expected a live scope')
  await flushPromises()
  return { service, scope, ports }
}

test('opens a port and its page, and hears of a port that closes', async () => {
  const links = new FakeLinkOpener()
  const { service, scope, ports } = await follow(links)
  const release = service.hold()
  const opening = ports.open(grafana)
  void ports.open(grafana)
  expect(ports.isOpening(grafana)).toBe(true)
  release()
  await opening
  await flushPromises()
  expect(service.asked).toEqual([['s-web', grafana]])
  expect([ports.isOpening(grafana), ports.openedOf(grafana)?.localPort]).toEqual([false, 3000])
  expect(links.opened).toEqual(['http://localhost:3000'])
  service.change([])
  await flushPromises()
  expect(ports.openedOf(grafana)).toBeUndefined()
  scope.stop()
  expect(service.listeningTo).toBe(0)
})

test('opens no browser for what is not a web page', async () => {
  const links = new FakeLinkOpener()
  const { service, ports } = await follow(links)
  service.schemes[3000] = ''
  await ports.open(grafana)
  expect([links.opened, service.nowOpen.length]).toEqual([[], 1])
})

test('keeps why a port did not open until the next try or until it is dismissed', async () => {
  const { service, ports } = await follow()
  service.error = serverPortsError('no_answer', 3000)
  await ports.open(grafana)
  expect(ports.failureOf(grafana)?.code).toBe('serverports.no_answer')
  ports.dismiss(grafana)
  expect(ports.failures.value).toEqual([])
  await ports.open(grafana)
  service.error = null
  await ports.open(grafana)
  expect(ports.failures.value).toEqual([])
})

test('a browser that does not open leaves the port open', async () => {
  const { service, ports } = await follow({ open: () => Promise.reject(new Error('no browser')) })
  await ports.open(grafana)
  expect(ports.failureOf(grafana)?.code).toBe('serverports.no_browser')
  expect(service.nowOpen).toHaveLength(1)
})
