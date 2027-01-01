import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import {
  container,
  dockerError,
  FakeDockerService,
  stopped,
  usageOf,
} from '../../../services/docker/__tests__/FakeDockerService'
import { mountDocker } from './mountDocker'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

const mb = 1024 ** 2
const shop = { project: 'shop', folder: '/srv/shop' }
const containers = () => [
  container('api', shop),
  container('db', shop),
  container('job', { ...shop, ...stopped }),
  container('worker'),
]

function measuredDocker(): FakeDockerService {
  const docker = new FakeDockerService()
  docker.usageFound.containers = [
    usageOf('api', { cpu: 0.115, memory: 318 * mb, limit: 1024 * mb }),
    usageOf('db', { cpu: 0.004, memory: 1229 * mb }),
    usageOf('worker', { cpu: 0.342, memory: 489 * mb, limit: 512 * mb }),
  ]
  return docker
}

test('each running container has its CPU and memory, and its project the sum', async () => {
  const { wrapper, row, inRow } = await mountDocker(containers(), measuredDocker())
  const texts = (name: string) =>
    row(name)
      .findAll('.meter .text')
      .map((text) => text.text())
  expect(wrapper.text()).toContain('CPU is a share of the 4 cores. Updates every 5 seconds.')
  expect(texts('api')).toEqual(['12%', '318 MB of 1.0 GB'])
  expect(texts('db')).toEqual(['0.4%', '1.2 GB'])
  expect(texts('job')).toEqual([])
  expect(texts('worker')).toEqual(['34%', '96% of 512 MB'])
  expect(wrapper.findAll('.alarming')).toHaveLength(1)
  expect(wrapper.findAll('.usage').map((text) => text.text())).toEqual(['12% CPU, 1.5 GB memory'])
  await inRow('worker', 'container-details')
  expect(row('worker').get('dl').text()).toContain('34% of the server, 1.37 of 4 cores')
  expect(row('worker').get('dl').text()).toContain('489 MB of the 512 MB it may use (96%)')
})

test('a server that counts no memory says so', async () => {
  const docker = measuredDocker()
  const counted = docker.usageFound.containers
  docker.usageFound.countsMemory = false
  docker.usageFound.containers = counted.map((item) => ({ ...item, memory: 0, limit: 0 }))
  const { row, wrapper } = await mountDocker(containers(), docker)
  expect(row('api').text()).toContain('Not counted here')
  expect(wrapper.get('.usage').text()).toBe('12% CPU')
  expect(wrapper.find('.alarming').exists()).toBe(false)
})

test('the numbers are on their way at first, but not for one that keeps restarting', async () => {
  const docker = measuredDocker()
  docker.usage = () => new Promise(() => {})
  const failing = container('loop', { condition: 'failing', status: 'Restarting (1)' })
  const { row } = await mountDocker([...containers(), failing], docker)
  expect(row('api').get('.meter .text').text()).toBe('Reading…')
  expect(row('loop').find('.meter').exists()).toBe(false)
})

test('the list goes on when Docker does not measure', async () => {
  const docker = measuredDocker()
  docker.usageError = dockerError('refused', { message: 'context deadline exceeded' })
  const { wrapper, inRow } = await mountDocker(containers(), docker)
  expect(wrapper.text()).toContain(
    'CPU and memory could not be read. Docker says: context deadline exceeded',
  )
  expect(wrapper.find('.meter').exists()).toBe(false)
  await inRow('api', 'restart-container')
  expect(docker.changes).toEqual([['restart', 'id-api']])
})

test('Docker measures only while the containers show and one runs', async () => {
  const docker = measuredDocker()
  const { click } = await mountDocker(containers(), docker)
  expect(docker.measured).toHaveLength(1)
  await click('[name=docker-images]')
  await click('[name=docker-containers]')
  expect(docker.measured).toHaveLength(2)
  docker.containers = [container('job', stopped)]
  await click('[name=refresh-docker]')
  await flushPromises()
  await click('[name=docker-images]')
  await click('[name=docker-containers]')
  expect(docker.measured).toHaveLength(2)
})

test('glass.css finds none of its own classes in a container', async () => {
  // PR 122 and PR 124 met here: .main moved the name away from its bars in Liquid Glass.
  const { row } = await mountDocker(containers(), measuredDocker())
  expect(row('api').find('.meter').exists()).toBe(true)
  expect(row('api').findAll('.main, .bar')).toEqual([])
})
