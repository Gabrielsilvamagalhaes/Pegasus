import type {
  DockerImages,
  DockerNetwork,
  DockerOverview,
  DockerSwarm,
  DockerUsage,
  DockerVolume,
  ImageName,
} from '../../types/docker/docker'
import type { TerminalSize } from '../../types/terminal/terminal'
import type { Bound } from '../bound'
import type { DockerService } from './dockerService'

/** The functions of DockerService in internal/app. */
export interface DockerBindings {
  DockerOverview(id: string): PromiseLike<Bound<DockerOverview>>
  DockerImages(id: string): PromiseLike<Bound<DockerImages>>
  DockerUsage(id: string): PromiseLike<Bound<DockerUsage>>
  DockerVolumes(id: string): PromiseLike<Bound<DockerVolume[]>>
  DockerNetworks(id: string): PromiseLike<Bound<DockerNetwork[]>>
  DockerSwarm(id: string): PromiseLike<Bound<DockerSwarm>>
  DockerOtherUser(id: string): PromiseLike<string>
  UseDockerUser(id: string, user: string): PromiseLike<void>
  ChangeContainers(id: string, action: string, containers: string[]): PromiseLike<void>
  RemoveDockerImages(id: string, images: ImageName[]): PromiseLike<void>
  RemoveDockerVolumes(id: string, names: string[]): PromiseLike<void>
  OpenContainerShell(
    id: string,
    container: string,
    name: string,
    size: TerminalSize,
  ): PromiseLike<string>
  FollowContainerLogs(
    id: string,
    container: string,
    name: string,
    size: TerminalSize,
  ): PromiseLike<string>
}

/** The only null that Go sends here is a list without items. */
function filled(sent: unknown): unknown {
  if (sent === null) return []
  if (Array.isArray(sent)) return sent.map(filled)
  if (typeof sent !== 'object') return sent
  return Object.fromEntries(Object.entries(sent).map(([key, value]) => [key, filled(value)]))
}

async function read<T>(call: PromiseLike<Bound<T>>): Promise<T> {
  return filled(await call) as T
}

/**
 * Creates the DockerService that talks to the Go backend.
 *
 * @example createWailsDockerService(dockerBindings)
 */
export function createWailsDockerService(bindings: DockerBindings): DockerService {
  return {
    overview: async (id) => read<DockerOverview>(bindings.DockerOverview(id)),
    images: async (id) => read<DockerImages>(bindings.DockerImages(id)),
    usage: async (id) => read<DockerUsage>(bindings.DockerUsage(id)),
    volumes: async (id) => read<DockerVolume[]>(bindings.DockerVolumes(id)),
    networks: async (id) => read<DockerNetwork[]>(bindings.DockerNetworks(id)),
    swarm: async (id) => read<DockerSwarm>(bindings.DockerSwarm(id)),
    otherUser: async (id) => bindings.DockerOtherUser(id),
    useUser: async (id, user) => bindings.UseDockerUser(id, user),
    change: async (id, action, containerIds) =>
      bindings.ChangeContainers(id, action, [...containerIds]),
    removeImages: async (id, images) =>
      bindings.RemoveDockerImages(
        id,
        images.map(({ id, repository, tag }) => ({ id, repository, tag })),
      ),
    removeVolumes: async (id, names) => bindings.RemoveDockerVolumes(id, [...names]),
    open: async (id, program, container, size) =>
      program === 'shell'
        ? bindings.OpenContainerShell(id, container.id, container.name, size)
        : bindings.FollowContainerLogs(id, container.id, container.name, size),
  }
}
