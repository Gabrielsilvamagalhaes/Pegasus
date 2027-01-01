import { expect, test } from 'vitest'
import {
  dockerError,
  FakeDockerService,
} from '../../../services/docker/__tests__/FakeDockerService'
import type { DockerImage } from '../../../types/docker/docker'
import { imageKey } from '../imageNames'
import { useDockerRemoval } from '../useDockerRemoval'

const redis = { id: 'sha256:a', repository: 'redis', tag: '7', size: '41MB', usedBy: 0 }

function removalOf(docker: FakeDockerService) {
  const reads: string[] = []
  const refresh = async () => {
    reads.push('read')
  }
  const run = (images: readonly DockerImage[]) => docker.removeImages('s', images)
  return { reads, ...useDockerRemoval<DockerImage>({ keyOf: imageKey, run, refresh }) }
}

test('an image that is going is not removed twice', async () => {
  const docker = new FakeDockerService()
  const { remove, removing, reads } = removalOf(docker)
  const release = docker.hold()
  const first = remove([redis])
  await remove([redis])
  expect(removing.size).toBe(1)
  release()
  await first
  expect(docker.removals).toEqual([['redis:7']])
  expect([removing.size, reads.length]).toEqual([0, 1])
})

test('a failure is kept until the next removal, and the images are read again', async () => {
  const docker = new FakeDockerService()
  docker.changeError = dockerError('image_changed')
  const { remove, failed, reads } = removalOf(docker)
  await remove([redis])
  expect(failed.value?.failure.code).toBe('docker.image_changed')
  expect(reads).toHaveLength(1)
  docker.changeError = null
  await remove([redis])
  expect(failed.value).toBeNull()
})
