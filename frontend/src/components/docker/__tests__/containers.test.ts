import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import {
  container,
  dockerError,
  stopped,
} from '../../../services/docker/__tests__/FakeDockerService'
import { mountDocker } from './mountDocker'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

const shop = { project: 'shop', folder: '/srv/shop' }
const containers = () => [
  container('web-api', { ...shop, ports: ['0.0.0.0:8080 → 80/tcp'] }),
  container('redis', { ...shop, ...stopped }),
  container('worker', { condition: 'failing', status: 'Restarting (1) 5 seconds ago' }),
]

test('shows the containers by project with their state', async () => {
  const { wrapper, row, inRow } = await mountDocker(containers())
  expect(wrapper.get('h2').text()).toBe('Docker on web-1')
  expect(wrapper.text()).toContain('Engine 27.5.1, Compose 2.32.4')
  expect(wrapper.findAll('.title strong').map((name) => name.text())).toEqual([
    'shop',
    'Not in a project',
  ])
  expect(wrapper.text()).toContain('/srv/shop')
  expect(wrapper.get('.title').text()).toContain('1 of 2 running')
  expect(row('web-api').get('.line').text()).toBe('0.0.0.0:8080 → 80/tcp')
  expect(row('redis').get('.line').text()).toBe('Exited (0) 3 hours ago')
  expect(row('worker').get('[role=img]').attributes('aria-label')).toBe('Failing')
  await inRow('web-api', 'container-details')
  expect(row('web-api').get('dl').text()).toContain('acme/web-api:1')
})

test('the filter and the fold hide rows', async () => {
  const { wrapper, click } = await mountDocker(containers())
  const names = () => wrapper.findAll('[data-container]').filter((item) => item.isVisible())
  await wrapper.get('[name=container-filter]').setValue('red')
  expect(names().map((item) => item.attributes('data-container'))).toEqual(['redis'])
  await wrapper.get('[name=container-filter]').setValue('nope')
  expect(wrapper.text()).toContain('No container matches the filter.')
  await wrapper.get('[name=container-filter]').setValue('')
  await click('[name=toggle-project]')
  expect(names()).toHaveLength(1)
})

test('a state shows only its containers, and says how many there are', async () => {
  const { wrapper, click } = await mountDocker(containers())
  const names = () =>
    wrapper.findAll('[data-container]').map((item) => item.attributes('data-container'))
  const states = wrapper.findAll('[name^=show-]')
  expect(states.map((state) => state.text())).toEqual([
    'All 3',
    'Running 1',
    'Stopped 1',
    'Failing 1',
  ])
  await click('[name=show-stopped]')
  expect(names()).toEqual(['redis'])
  expect(wrapper.get('[name=show-stopped]').attributes('aria-pressed')).toBe('true')
  await wrapper.get('[name=container-filter]').setValue('web')
  expect(wrapper.text()).toContain('No container matches the filter.')
  await click('[name=show-all]')
  expect(names()).toEqual(['web-api'])
})

test('stop asks first, says what goes on, and shows how it ended', async () => {
  const { docker, row, inRow } = await mountDocker(containers())
  await inRow('web-api', 'stop-container')
  expect(row('web-api').text()).toContain('Stop web-api?')
  expect(document.activeElement?.getAttribute('name')).toBe('cancel-docker')
  await inRow('web-api', 'cancel-docker')
  expect(docker.changes).toEqual([])
  const release = docker.hold()
  await inRow('web-api', 'stop-container')
  await inRow('web-api', 'confirm-docker')
  expect(row('web-api').get('.line').text()).toBe('Stopping…')
  expect(row('web-api').find('[name=stop-container]').exists()).toBe(false)
  release()
  await flushPromises()
  expect(docker.changes).toEqual([['stop', 'id-web-api']])
  expect(row('web-api').get('.line').text()).toBe('Exited (0) 3 hours ago')
})

test('restart and start ask nothing', async () => {
  const { docker, inRow } = await mountDocker(containers())
  await inRow('web-api', 'restart-container')
  await inRow('redis', 'start-container')
  expect(docker.changes).toEqual([
    ['restart', 'id-web-api'],
    ['start', 'id-redis'],
  ])
})

test('a project stops as a whole after a question, and starts again', async () => {
  const { wrapper, docker, click } = await mountDocker([
    container('api', shop),
    container('db', shop),
  ])
  await click('[name=stop-project]')
  expect(wrapper.text()).toContain('Stop the 2 running containers of shop?')
  await click('[name=confirm-docker]')
  await click('[name=start-project]')
  expect(docker.changes).toEqual([
    ['stop', 'id-api', 'id-db'],
    ['start', 'id-api', 'id-db'],
  ])
})

test('says what Docker refused until it is dismissed', async () => {
  const { wrapper, docker, inRow, click } = await mountDocker(containers())
  docker.changeError = dockerError('refused', { message: 'port is already allocated' })
  await inRow('redis', 'start-container')
  const said = 'redis did not start. Docker says: port is already allocated'
  expect(wrapper.get('[role=alert]').text()).toBe(said)
  await click('[name=dismiss-docker-failure]')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
})

test('the menu copies, and removes only what is stopped, after a question', async () => {
  const { wrapper, docker, clipboard, inRow, click } = await mountDocker(containers())
  await inRow('web-api', 'container-menu')
  expect(wrapper.find('[name=remove-container]').exists()).toBe(false)
  await click('[name=copy-id]')
  expect(clipboard.text).toBe('id-web-api')
  await inRow('redis', 'container-menu')
  expect(wrapper.find('[name=menu-shell]').exists()).toBe(false)
  await click('[name=remove-container]')
  expect(docker.changes).toEqual([])
  await click('[name=confirm-docker]')
  expect(docker.changes).toEqual([['remove', 'id-redis']])
  expect(wrapper.find('[data-container=redis]').exists()).toBe(false)
})

test('a shell and the logs open in a tab in front, named after the container', async () => {
  const { docker, tabs, inRow } = await mountDocker(containers())
  await inRow('web-api', 'open-shell')
  expect(tabs.activeTab).toMatchObject({
    sessionId: 'shell-of-web-api',
    address: tabs.tabs[0]?.address,
    program: { kind: 'docker-shell', name: 'web-api' },
  })
  await inRow('worker', 'follow-logs')
  expect(docker.opened).toEqual([
    ['shell', 'web-api'],
    ['logs', 'worker'],
  ])
})
