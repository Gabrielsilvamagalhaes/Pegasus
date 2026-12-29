import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import {
  container,
  dockerError,
  FakeDockerService,
} from '../../../services/docker/__tests__/FakeDockerService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { dockerWidths, useDockerPanelStore } from '../../../stores/docker/useDockerPanelStore'
import { mountDocker } from './mountDocker'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

function failing(kind: string, params?: Record<string, string>): FakeDockerService {
  const docker = new FakeDockerService()
  docker.error = dockerError(kind, params)
  return docker
}

test.each([
  ['not_found', 'Not found', 'Docker is not on this server', ''],
  ['no_permission', 'No permission', 'deploy cannot use Docker', 'sudo usermod -aG docker deploy'],
  ['not_running', 'Engine not answering', 'Docker is not running', 'sudo systemctl start docker'],
])('says what is wrong: %s', async (kind, state, title, command) => {
  const { wrapper, docker, clipboard, click } = await mountDocker([], failing(kind))
  expect(wrapper.get('.heading').text()).toContain(state)
  expect(wrapper.get('h3').text()).toBe(title)
  if (command) {
    await click('[name=copy-docker-command]')
    expect(clipboard.text).toBe(command)
  }
  expect(wrapper.find('.command').exists()).toBe(command !== '')
  docker.error = null
  await click('[name=retry-docker]')
  expect(wrapper.text()).toContain('There are no containers on this server.')
})

test('an unknown failure is told in the words of the server', async () => {
  const { wrapper } = await mountDocker([], failing('refused', { message: 'the disk is full' }))
  expect(wrapper.get('h3').text()).toBe('Docker could not be read')
  expect(wrapper.text()).toContain('Docker says: the disk is full')
})

test('refresh reads again, and what was typed stays through a failure', async () => {
  const { wrapper, docker, click } = await mountDocker([container('api')])
  await wrapper.get('[name=container-filter]').setValue('a')
  docker.error = dockerError('not_running')
  await click('[name=refresh-docker]')
  expect(wrapper.get('[name=container-filter]').isVisible()).toBe(false)
  docker.error = null
  await click('[name=retry-docker]')
  const field = wrapper.get<HTMLInputElement>('[name=container-filter]')
  expect([field.isVisible(), field.element.value]).toEqual([true, 'a'])
})

test('another session on the same server starts nothing over, and its end does not either', async () => {
  const { wrapper, docker, terminal, tabs, inRow } = await mountDocker([container('api')])
  await inRow('api', 'container-details')
  await inRow('api', 'open-shell')
  expect(wrapper.find('dl').exists()).toBe(true)
  expect(docker.asked).toEqual(['s-web'])
  tabs.adopt(terminal, liveSession('s-db', { address: '10.9.9.9', label: 'db-1' }))
  tabs.activate(tabs.tabs.at(-1)?.tabId ?? '')
  await flushPromises()
  expect(wrapper.get('h2').text()).toBe('Docker on db-1')
  expect(docker.asked.at(-1)).toBe('s-db')
})

test('a new session on the server tries again what failed', async () => {
  const { wrapper, docker, terminal, tabs } = await mountDocker([], failing('no_permission'))
  docker.error = null
  tabs.activate(tabs.adopt(terminal, liveSession('s-new', { label: 'web-1', user: 'deploy' })))
  await flushPromises()
  expect(docker.asked).toEqual(['s-web', 's-new'])
  expect(wrapper.find('[name=retry-docker]').exists()).toBe(false)
})

test('a session that ends while it is asked hands the question on', async () => {
  const { wrapper, docker, terminal, tabs, click } = await mountDocker([container('api')])
  tabs.activate(tabs.adopt(terminal, liveSession('s-shell', { label: 'web-1', user: 'deploy' })))
  await flushPromises()
  const answer = docker.overview.bind(docker)
  docker.overview = (id) => (id === 's-shell' ? new Promise(() => {}) : answer(id))
  docker.containers = [container('web')]
  await click('[name=refresh-docker]')
  terminal.end('exited', 's-shell')
  await flushPromises()
  expect(wrapper.find('[data-container=web]').exists()).toBe(true)
})

test('without a session it says so, and closes', async () => {
  const { wrapper, tabs, terminal, click } = await mountDocker()
  for (const { tabId } of [...tabs.tabs]) await tabs.close(terminal, tabId)
  await flushPromises()
  expect(wrapper.text()).toContain('No session in front')
  await click('[name=close-docker]')
  expect(useDockerPanelStore().isOpen).toBe(false)
  expect(wrapper.find('aside').exists()).toBe(false)
})

test('offers a user that may use Docker, runs it as that one, and goes back', async () => {
  const docker = failing('no_permission')
  docker.allowedUser = 'ops'
  docker.containers = [container('api')]
  const { wrapper, click } = await mountDocker([container('api')], docker)
  expect(wrapper.text()).toContain('deploy may act as ops on this server')
  expect(wrapper.find('.command').exists()).toBe(false)
  expect(docker.user).toBe('')
  await click('[name=use-docker-user]')
  expect(docker.user).toBe('ops')
  expect(wrapper.text()).toContain('Docker runs as ops here, with sudo.')
  expect(wrapper.find('[data-container=api]').exists()).toBe(true)
  await click('[name=stop-docker-user]')
  expect(wrapper.get('h3').text()).toBe('deploy cannot use Docker')
})

test('says that the other user was refused, and stops using it', async () => {
  const { wrapper, docker, click } = await mountDocker(
    [],
    failing('user_refused', { message: 'ops' }),
  )
  expect(wrapper.get('.heading').text()).toContain('No permission')
  expect(wrapper.get('h3').text()).toBe('deploy cannot act as ops')
  await click('[name=stop-docker-user]')
  expect(docker.user).toBe('')
  expect(wrapper.get('h3').text()).toBe('deploy cannot use Docker')
})

test('says why the choice of a user was not kept', async () => {
  const docker = failing('no_permission')
  docker.allowedUser = 'ops'
  docker.userError = dockerError('unknown')
  const { wrapper, click } = await mountDocker([], docker)
  await click('[name=use-docker-user]')
  expect(wrapper.get('[role=alert]').text()).toBe('The server did not run the command: unknown')
})

test('the edge changes the width, which is remembered', async () => {
  const { wrapper, width } = await mountDocker()
  const handle = wrapper.get('[role=separator]')
  expect(handle.attributes('aria-valuenow')).toBe(String(dockerWidths.usual))
  await handle.trigger('keydown', { key: 'ArrowLeft' })
  expect(width.saved).toBeGreaterThan(dockerWidths.usual)
  expect(handle.attributes('aria-valuenow')).toBe(String(width.saved))
})
