import { expect, test } from 'vitest'
import type { ImageName } from '../../../types/docker/docker'
import type { TerminalSize } from '../../../types/terminal/terminal'
import { createWailsDockerService, type DockerBindings } from '../wailsDockerService'

class FakeDockerBindings implements DockerBindings {
  readonly calls: unknown[][] = []
  DockerOverview: DockerBindings['DockerOverview'] = async () => ({
    engine: '27',
    compose: '',
    user: '',
    containers: null,
  })
  DockerImages: DockerBindings['DockerImages'] = async () => ({ images: null, size: '1GB' })
  DockerUsage: DockerBindings['DockerUsage'] = async () => ({
    cores: 4,
    memory: 8,
    countsMemory: true,
    containers: null,
  })
  DockerVolumes: DockerBindings['DockerVolumes'] = async () => [
    {
      name: 'v',
      driver: 'local',
      folder: '/v',
      project: '',
      created: '',
      size: -1,
      usedBy: null,
    },
  ]
  DockerNetworks: DockerBindings['DockerNetworks'] = async () => null
  DockerSwarm: DockerBindings['DockerSwarm'] = async () => ({
    role: 'none',
    nodes: null,
    services: null,
    managers: ['10.0.0.1'],
  })

  async DockerOtherUser(): Promise<string> {
    return 'ops'
  }

  async UseDockerUser(...call: [string, string]): Promise<void> {
    this.calls.push(['user', ...call])
  }

  async ChangeContainers(...call: [string, string, string[]]): Promise<void> {
    this.calls.push(call)
  }

  async RemoveDockerImages(...call: [string, ImageName[]]): Promise<void> {
    this.calls.push(['remove', ...call])
  }

  async RemoveDockerVolumes(...call: [string, string[]]): Promise<void> {
    this.calls.push(['delete', ...call])
  }

  async OpenContainerShell(...call: [string, string, string, TerminalSize]): Promise<string> {
    this.calls.push(['shell', ...call])
    return 'a'
  }

  async FollowContainerLogs(...call: [string, string, string, TerminalSize]): Promise<string> {
    this.calls.push(['logs', ...call])
    return 'b'
  }
}

test('a list that Go leaves out is empty', async () => {
  const service = createWailsDockerService(new FakeDockerBindings())
  expect(await service.overview('s')).toEqual({
    engine: '27',
    compose: '',
    user: '',
    containers: [],
  })
  expect(await service.images('s')).toEqual({ images: [], size: '1GB' })
  expect((await service.usage('s')).containers).toEqual([])
  expect(await service.volumes('s')).toMatchObject([{ name: 'v', usedBy: [] }])
  expect(await service.networks('s')).toEqual([])
  expect(await service.swarm('s')).toEqual({
    role: 'none',
    nodes: [],
    services: [],
    managers: ['10.0.0.1'],
  })
})

test('changes containers and opens their programs', async () => {
  const bindings = new FakeDockerBindings()
  const service = createWailsDockerService(bindings)
  const size = { columns: 80, rows: 24 }
  await service.change('s', 'stop', ['1', '2'])
  expect(await service.open('s', 'shell', { id: '1', name: 'web' }, size)).toBe('a')
  expect(await service.open('s', 'logs', { id: '1', name: 'web' }, size)).toBe('b')
  expect(bindings.calls).toEqual([
    ['s', 'stop', ['1', '2']],
    ['shell', 's', '1', 'web', size],
    ['logs', 's', '1', 'web', size],
  ])
})

test('removes images by their names alone', async () => {
  const bindings = new FakeDockerBindings()
  const name = { id: 'sha256:a', repository: 'redis', tag: '7' }
  const image = { ...name, size: '41MB', usedBy: 0 }
  await createWailsDockerService(bindings).removeImages('s', [image])
  expect(bindings.calls).toEqual([['remove', 's', [name]]])
})

test('removes volumes by name', async () => {
  const bindings = new FakeDockerBindings()
  await createWailsDockerService(bindings).removeVolumes('s', ['old', 'older'])
  expect(bindings.calls).toEqual([['delete', 's', ['old', 'older']]])
})

test('finds another user and keeps the choice', async () => {
  const bindings = new FakeDockerBindings()
  const service = createWailsDockerService(bindings)
  expect(await service.otherUser('s')).toBe('ops')
  await service.useUser('s', 'ops')
  expect(bindings.calls).toEqual([['user', 's', 'ops']])
})
