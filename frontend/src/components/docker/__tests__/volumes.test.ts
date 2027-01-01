import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import {
  dockerError,
  FakeDockerService,
  volume,
} from '../../../services/docker/__tests__/FakeDockerService'
import type { DockerVolume } from '../../../types/docker/docker'
import { mountDocker } from './mountDocker'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

const mb = 1024 ** 2
const random = '0d68e45bcb0c9687e603268ca5226e0af99856654cb291b9b03e6924543582f5'
const pg = volume('pg', { size: 3277 * mb, usedBy: ['db', 'backup'] })
const old = volume('old', { size: 412 * mb, project: 'shop', created: '2026-06-20T12:00:00Z' })
const unnamed = volume(random, { size: 96 * mb })

/** Opens the volumes of a server. */
async function openVolumes(volumes: DockerVolume[]) {
  const docker = new FakeDockerService()
  docker.volumesFound = volumes
  const mounted = await mountDocker([], docker)
  await mounted.click('[name=docker-volumes]')
  const inVolume = (name: string, button: string) =>
    mounted.click(`[data-volume="${name}"] [name=${button}]`)
  const names = () =>
    mounted.wrapper.findAll('[data-volume]').map((row) => row.attributes('data-volume'))
  return { ...mounted, inVolume, names }
}

test('lists the volumes with their size, their origin and who uses them', async () => {
  const { wrapper } = await openVolumes([pg, old, unnamed])
  expect(wrapper.text()).toContain('3 volumes, 3.7 GB. 2 not used, 508 MB.')
  const row = (name: string) => wrapper.get(`[data-volume="${name}"]`)
  expect(row('pg').get('.line').text()).toBe(pg.folder)
  expect(row('pg').get('.fact').text()).toBe('3.2 GB')
  expect(row('pg').get('.detail').text()).toBe('db, backup')
  expect(row('old').get('.line').text()).toMatch(/^Project shop, .*2026/)
  expect(row('old').get('.line').attributes('title')).toBe(old.folder)
  expect(row(random).get('strong').text()).toBe('No name, 0d68e45bcb0c')
  const button = row('pg').get('[name=delete-volume]')
  expect(button.attributes('disabled')).toBeDefined()
  expect(button.attributes('title')).toBe('Used by db, backup. Remove the containers first.')
})

test('without sizes the sentences do without them', async () => {
  const { wrapper, click } = await openVolumes([pg, volume('old')])
  expect(wrapper.text()).toContain('2 volumes. 1 not used.')
  await click('[name=delete-unused-volumes]')
  await wrapper.get('[name=pick-volume]').setValue(true)
  expect(wrapper.get('[name=confirm-volumes]').text()).toBe('Delete 1 volume')
})

test('when containers have all of them there is nothing to delete', async () => {
  const { wrapper } = await openVolumes([pg])
  expect(wrapper.text()).toContain('1 volume, 3.2 GB. All of them are used by containers.')
  expect(wrapper.find('[name=delete-unused-volumes]').exists()).toBe(false)
})

test('deletes one volume, after a question', async () => {
  const { docker, wrapper, inVolume, click, names } = await openVolumes([pg, old])
  await inVolume('old', 'delete-volume')
  expect(wrapper.get('[role=alertdialog]').text()).toContain(
    'Delete old and the 412 MB of files in it? They are lost for good.',
  )
  expect(document.activeElement?.getAttribute('name')).toBe('cancel-docker')
  await click('[name=cancel-docker]')
  expect(docker.volumeRemovals).toEqual([])
  await inVolume('old', 'delete-volume')
  const release = docker.hold()
  await click('[name=confirm-docker]')
  expect(wrapper.get('[data-volume=old]').text()).toContain('Deleting…')
  release()
  await flushPromises()
  expect(docker.volumeRemovals).toEqual([['old']])
  expect(names()).toEqual(['pg'])
})

test.each([
  ['an unknown size', volume('old'), 'Delete old and the files in it? They are lost for good.'],
  ['nothing in it', volume('old', { size: 0 }), 'Delete old? It has no files in it.'],
])('the question about a volume with %s', async (_, asked, question) => {
  const { wrapper, inVolume } = await openVolumes([asked])
  await inVolume('old', 'delete-volume')
  expect(wrapper.get('[role=alertdialog] span').text()).toBe(question)
})

test('of several, only those without a name are ticked', async () => {
  const { docker, wrapper, click, names } = await openVolumes([pg, old, unnamed])
  await click('[name=delete-unused-volumes]')
  const boxes = () => wrapper.findAll<HTMLInputElement>('[name=pick-volume]')
  expect(boxes().map(({ element }) => element.checked)).toEqual([false, true])
  expect(document.activeElement?.getAttribute('name')).toBe('cancel-volumes')
  expect(wrapper.get('[name=confirm-volumes]').text()).toBe('Delete 1 volume, 96 MB')
  await boxes()[1]?.setValue(false)
  expect(wrapper.get('[name=confirm-volumes]').attributes('disabled')).toBeDefined()
  await boxes()[0]?.setValue(true)
  await boxes()[1]?.setValue(true)
  expect(wrapper.get('[name=confirm-volumes]').text()).toBe('Delete 2 volumes, 508 MB')
  await click('[name=confirm-volumes]')
  expect(docker.volumeRemovals).toEqual([['old', random]])
  expect(names()).toEqual(['pg'])
})

test('keeping all deletes nothing and forgets what was ticked', async () => {
  const { docker, wrapper, click, names } = await openVolumes([old])
  await click('[name=delete-unused-volumes]')
  await wrapper.get('[name=pick-volume]').setValue(true)
  await click('[name=cancel-volumes]')
  expect(docker.volumeRemovals).toEqual([])
  expect(names()).toEqual(['old'])
  await click('[name=delete-unused-volumes]')
  expect(wrapper.get<HTMLInputElement>('[name=pick-volume]').element.checked).toBe(false)
})

test('says what Docker did not delete, and deletes the others', async () => {
  const { docker, wrapper, click, inVolume, names } = await openVolumes([old, unnamed])
  docker.busyVolumes.add(random)
  await click('[name=delete-unused-volumes]')
  await wrapper.get('[name=pick-volume]').setValue(true)
  await click('[name=confirm-volumes]')
  expect(names()).toEqual([random])
  const alert = () => wrapper.get('[role=alert]').text()
  expect(alert()).toContain('Not all of the volumes were deleted. Docker says: volume is in use')
  docker.changeError = dockerError('invalid_volume')
  await inVolume(random, 'delete-volume')
  await click('[name=confirm-docker]')
  expect(alert()).toContain('No name, 0d68e45bcb0c was not deleted.')
})
