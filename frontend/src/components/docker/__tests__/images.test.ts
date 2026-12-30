import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import {
  dockerError,
  FakeDockerService,
} from '../../../services/docker/__tests__/FakeDockerService'
import type { DockerImage } from '../../../types/docker/docker'
import { mountDocker } from './mountDocker'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

function image(id: string, tag: string, over: Partial<DockerImage> = {}): DockerImage {
  return { id: `sha256:${id}`, repository: 'acme/web', tag, size: '205MB', usedBy: 0, ...over }
}

/** Opens the images of a server. */
async function openImages(images: DockerImage[]) {
  const docker = new FakeDockerService()
  docker.imagesFound = { images, size: '1GB' }
  const mounted = await mountDocker([], docker)
  await mounted.click('[name=docker-images]')
  const inImage = (name: string, button: string) =>
    mounted.click(`[data-image="${name}"] [name=${button}]`)
  const names = () =>
    mounted.wrapper.findAll('[data-image]').map((row) => row.attributes('data-image'))
  return { ...mounted, inImage, names }
}

test('removes one image, after a question', async () => {
  const { docker, wrapper, inImage, click, names } = await openImages([
    image('a', '1'),
    image('b', '2'),
  ])
  await inImage('acme/web:1', 'remove-image')
  expect(wrapper.get('[role=alertdialog]').text()).toContain('Remove acme/web:1? To use it again')
  expect(document.activeElement?.getAttribute('name')).toBe('cancel-docker')
  await click('[name=cancel-docker]')
  expect(docker.removals).toEqual([])
  await inImage('acme/web:1', 'remove-image')
  const release = docker.hold()
  await click('[name=confirm-docker]')
  const row = wrapper.get('[data-image="acme/web:1"]')
  expect(row.text()).toContain('Removing…')
  expect(row.find('[name=remove-image]').exists()).toBe(false)
  release()
  await flushPromises()
  expect(docker.removals).toEqual([['acme/web:1']])
  expect(names()).toEqual(['acme/web:2'])
})

test('an image that a container uses cannot be removed, and says why', async () => {
  const { wrapper } = await openImages([image('a', '1', { usedBy: 2 })])
  const button = wrapper.get('[name=remove-image]')
  expect(button.attributes('disabled')).toBeDefined()
  expect(button.attributes('title')).toBe('Used by 2 containers. Remove them first.')
  expect(wrapper.find('[name=remove-unused-images]').exists()).toBe(false)
})

test.each([
  ['one of two tags', [image('a', '1'), image('a', 'latest')], 'Remove the tag acme/web:1?'],
  [
    'one without a name',
    [image('3f9a1c07be42ffff', '<none>', { repository: '<none>' })],
    'Remove the image 3f9a1c07be42?',
  ],
])('the question tells what goes: %s', async (_, images, question) => {
  const { wrapper, click } = await openImages(images)
  await click('[name=remove-image]')
  expect(wrapper.get('[role=alertdialog]').text()).toContain(question)
})

test('removes all that no container uses', async () => {
  const { docker, wrapper, click, names } = await openImages([
    image('a', '1', { usedBy: 1 }),
    image('b', '2'),
    image('c', '3'),
  ])
  await click('[name=remove-unused-images]')
  expect(wrapper.get('[role=alertdialog]').text()).toContain(
    'Remove the 2 images that no container',
  )
  expect(wrapper.get('[name=confirm-docker]').text()).toBe('Remove 2 images')
  await click('[name=confirm-docker]')
  expect(docker.removals).toEqual([['acme/web:2', 'acme/web:3']])
  expect(names()).toEqual(['acme/web:1'])
  expect(wrapper.find('[name=remove-unused-images]').exists()).toBe(false)
})

test('says what Docker did not remove, and removes the others', async () => {
  const { docker, wrapper, click, inImage, names } = await openImages([
    image('a', '1'),
    image('b', '2'),
  ])
  docker.busyTags.add('1')
  await click('[name=remove-unused-images]')
  await click('[name=confirm-docker]')
  expect(names()).toEqual(['acme/web:1'])
  const alert = () => wrapper.get('[role=alert]').text()
  expect(alert()).toContain('Not all of the images were removed.')
  expect(alert()).toContain('Docker says: conflict: a container is using it')
  docker.changeError = dockerError('image_changed')
  await inImage('acme/web:1', 'remove-image')
  await click('[name=confirm-docker]')
  expect(alert()).toContain('acme/web:1 was not removed.')
  expect(alert()).toContain('This tag is on another image now.')
  await click('[name=dismiss-docker-failure]')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
})
