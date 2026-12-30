import { enableAutoUnmount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import {
  dockerError,
  FakeDockerService,
} from '../../../services/docker/__tests__/FakeDockerService'
import dockerList from '../dockerList.css?raw'
import { mountDocker } from './mountDocker'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

/** Opens one view and reads its sentence and its rows. */
async function openView(name: string, docker: FakeDockerService) {
  const mounted = await mountDocker([], docker)
  await mounted.click(`[name=docker-${name}]`)
  // The container list stays mounted and hidden.
  const visible = (selector: string) =>
    mounted.wrapper.findAll(selector).filter((item) => item.isVisible())
  const rows = visible('.row').map((row) =>
    row.findAll('strong, .tag, .line, .fact, .detail').map((part) => part.text()),
  )
  return {
    ...mounted,
    rows,
    text: visible('.list, .note')
      .map((part) => part.text())
      .join(''),
  }
}

test('lists the images and what they take', async () => {
  const docker = new FakeDockerService()
  docker.imagesFound = {
    size: '1.18GB',
    images: [
      { id: 'a', repository: 'postgres', tag: '17', size: '438MB', usedBy: 1 },
      { id: 'b', repository: '<none>', tag: '<none>', size: '12.5MB', usedBy: 0 },
    ],
  }
  const { text, rows } = await openView('images', docker)
  expect(text).toContain('2 images, 1.18 GB. 1 is not used by any container.')
  expect(rows).toEqual([
    ['postgres', '17', '438 MB', '1 container'],
    ['No name', 'No tag', '12.5 MB', 'Not used'],
  ])
})

test('lists the volumes and who uses them', async () => {
  const docker = new FakeDockerService()
  const folder = '/var/lib/docker/volumes/pg/_data'
  docker.volumesFound = [{ name: 'pg', driver: 'local', folder, usedBy: ['db', 'backup'] }]
  const { text, rows } = await openView('volumes', docker)
  expect(text).toContain('1 volume. All of them are used by containers.')
  expect(rows).toEqual([['pg', folder, 'db, backup', 'local']])
})

test('lists the networks with their addresses', async () => {
  const docker = new FakeDockerService()
  docker.networksFound = [
    { name: 'shop', driver: 'bridge', subnets: ['172.18.0.0/16'], isBuiltIn: false, usedBy: 3 },
    { name: 'host', driver: 'host', subnets: [], isBuiltIn: true, usedBy: 0 },
    { name: 'none', driver: 'null', subnets: [], isBuiltIn: true, usedBy: 0 },
  ]
  const { text, rows } = await openView('networks', docker)
  expect(text).toContain('3 networks, 2 of them made by Docker.')
  expect(rows).toEqual([
    ['shop', '172.18.0.0/16', 'bridge', '3 containers'],
    ['host', 'The network of the server', 'host', '0 containers'],
    ['none', 'No network', 'null', '0 containers'],
  ])
})

test('lists the nodes and the services of a swarm', async () => {
  const docker = new FakeDockerService()
  const node = { address: '10.0.4.12', state: 'Ready', availability: 'Active' }
  const service = { image: 'acme/api:1', isGlobal: false, ports: ['80 → 8080/tcp'] }
  docker.swarmFound = {
    role: 'manager',
    managers: [],
    nodes: [
      { ...node, name: 'web-1', managerStatus: 'Leader' },
      { ...node, name: 'web-2', state: 'Down', availability: 'Drain', managerStatus: '' },
    ],
    services: [
      { ...service, name: 'api', running: '1', wanted: '3' },
      { ...service, name: 'agent', running: '2', wanted: '2', isGlobal: true, ports: [] },
    ],
  }
  const { wrapper, text, rows } = await openView('swarm', docker)
  expect(text).toContain('This server is a manager. The swarm has 2 nodes and 2 services.')
  expect(rows).toEqual([
    ['web-1', 'Leader', '10.0.4.12', 'Ready', 'Active'],
    ['web-2', 'Worker', '10.0.4.12', 'Down', 'Drained'],
    ['api', 'acme/api:1', '1/3', '80 → 8080/tcp'],
    ['agent', 'acme/api:1', '2/2', 'One on each node'],
  ])
  expect(wrapper.findAll('.bad').map((fact) => fact.text())).toEqual(['Down', '1/3'])
})

test.each([
  ['none', 'Not in a swarm'],
  ['worker', 'Open the panel on one of these: 10.0.4.12.'],
] as const)('says why it lists no swarm: %s', async (role, said) => {
  const docker = new FakeDockerService()
  docker.swarmFound = { role, nodes: [], services: [], managers: ['10.0.4.12'] }
  expect((await openView('swarm', docker)).text).toContain(said)
})

test('a list that cannot be read says why', async () => {
  const { wrapper, docker, click } = await openView('images', new FakeDockerService())
  docker.volumes = () => Promise.reject(dockerError('unreadable'))
  await click('[name=docker-volumes]')
  expect(wrapper.get('[role=alert]').text()).toContain('Pegasus cannot read')
})

// A box with 25 images was cut at the end of the panel, and nothing scrolled. No unit test
// can see that, so this holds on to what prevents it.
test('a list is as tall as its rows, for the panel to scroll', () => {
  expect(dockerList).toMatch(/\.list \{[^}]*grid-auto-rows: max-content;[^}]*overflow: auto;/)
})
