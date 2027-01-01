import type {
  Container,
  ContainerAction,
  ContainerProgram,
  ContainerUsage,
  DockerImages,
  DockerNetwork,
  DockerOverview,
  DockerSwarm,
  DockerUsage,
  DockerVolume,
  ImageName,
} from '../../../types/docker/docker'
import type { TerminalSessionId, TerminalSize } from '../../../types/terminal/terminal'
import type { DockerService } from '../dockerService'

/** A container that runs, overridable field by field. Its ID is `id-<name>`. */
export function container(name: string, over: Partial<Container> = {}): Container {
  return {
    id: `id-${name}`,
    name,
    image: `acme/${name}:1`,
    condition: 'running',
    isUp: true,
    status: 'Up 6 days',
    ports: [],
    published: [],
    networks: ['bridge'],
    volumes: [],
    project: '',
    folder: '',
    ...over,
  }
}

/** A volume that no container has, overridable field by field. */
export function volume(name: string, over: Partial<DockerVolume> = {}): DockerVolume {
  return {
    name,
    driver: 'local',
    folder: `/var/lib/docker/volumes/${name}/_data`,
    project: '',
    created: '',
    size: -1,
    usedBy: [],
    ...over,
  }
}

/** What the container `name` uses, without a limit of its own. */
export function usageOf(name: string, over: Partial<ContainerUsage> = {}): ContainerUsage {
  return { id: `id-${name}`, cpu: 0, memory: 0, limit: 0, ...over }
}

/** An error of the backend, such as "not_running". */
export function dockerError(kind: string, params: Record<string, string> = {}): Error {
  return new Error(kind, { cause: { code: `docker.${kind}`, detail: kind, params } })
}

/** What turns a container into one that is stopped. */
export const stopped: Partial<Container> = {
  condition: 'stopped',
  isUp: false,
  status: 'Exited (0) 3 hours ago',
}

/**
 * A Docker engine in memory. Set `error` to make every read reject with it, and
 * `changeError` for the changes. Images whose tag is in `busyTags` and volumes whose name is in
 * `busyVolumes` are not removed. `hold` keeps a change from settling until its result is called.
 */
export class FakeDockerService implements DockerService {
  error: Error | null = null
  changeError: Error | null = null
  containers: Container[] = []
  imagesFound: DockerImages = { images: [], size: '' }
  /** A server with 4 cores and 8 GB, and why it cannot be measured. */
  usageFound: DockerUsage = { cores: 4, memory: 8 * 1024 ** 3, countsMemory: true, containers: [] }
  usageError: Error | null = null
  /** The sessions over which the containers were measured. */
  readonly measured: TerminalSessionId[] = []
  volumesFound: DockerVolume[] = []
  networksFound: DockerNetwork[] = []
  swarmFound: DockerSwarm = { role: 'none', nodes: [], services: [], managers: [] }
  /** The sessions that were asked, in order. */
  readonly asked: TerminalSessionId[] = []
  readonly changes: [ContainerAction, ...string[]][] = []
  /** The images of each removal, as "repository:tag". */
  readonly removals: string[][] = []
  /** The volumes of each removal. */
  readonly volumeRemovals: string[][] = []
  readonly busyVolumes = new Set<string>()
  readonly busyTags = new Set<string>()
  readonly opened: [ContainerProgram, string][] = []
  /** The size of the last program. */
  openedSize: TerminalSize | null = null
  /** Who sudo lets the user act as, who Docker runs as, and why that cannot be kept. */
  allowedUser = ''
  user = ''
  userError: Error | null = null
  private held: Promise<void> = Promise.resolve()

  hold(): () => void {
    let release = () => {}
    this.held = new Promise((resolve) => {
      release = resolve
    })
    return () => release()
  }

  private answer<T>(id: TerminalSessionId, value: T): Promise<T> {
    this.asked.push(id)
    return this.error ? Promise.reject(this.error) : Promise.resolve(value)
  }

  overview(id: TerminalSessionId): Promise<DockerOverview> {
    return this.answer(id, {
      engine: '27.5.1',
      compose: '2.32.4',
      user: this.user,
      containers: this.containers,
    })
  }

  images(id: TerminalSessionId): Promise<DockerImages> {
    return this.answer(id, this.imagesFound)
  }

  async usage(id: TerminalSessionId): Promise<DockerUsage> {
    this.measured.push(id)
    if (this.usageError) throw this.usageError
    return this.usageFound
  }

  volumes(id: TerminalSessionId): Promise<DockerVolume[]> {
    return this.answer(id, this.volumesFound)
  }

  networks(id: TerminalSessionId): Promise<DockerNetwork[]> {
    return this.answer(id, this.networksFound)
  }

  swarm(id: TerminalSessionId): Promise<DockerSwarm> {
    return this.answer(id, this.swarmFound)
  }

  async otherUser(): Promise<string> {
    return this.allowedUser
  }

  /** Docker then answers, as it does for a user in its group. */
  async useUser(_: TerminalSessionId, user: string): Promise<void> {
    if (this.userError) throw this.userError
    this.user = user
    this.error = user ? null : dockerError('no_permission')
  }

  async change(
    _: TerminalSessionId,
    action: ContainerAction,
    containerIds: readonly string[],
  ): Promise<void> {
    this.changes.push([action, ...containerIds])
    await this.held
    if (this.changeError) throw this.changeError
    const changed = (item: Container) => containerIds.includes(item.id)
    if (action === 'remove') this.containers = this.containers.filter((item) => !changed(item))
    const after = action === 'stop' ? stopped : container('any', { status: 'Up 1 second' })
    const { condition, isUp, status } = { ...container('any'), ...after }
    this.containers = this.containers.map((item) =>
      changed(item) ? { ...item, condition, isUp, status } : item,
    )
  }

  async removeImages(_: TerminalSessionId, images: readonly ImageName[]): Promise<void> {
    const nameOf = ({ repository, tag }: ImageName) => `${repository}:${tag}`
    const names = images.map(nameOf)
    this.removals.push(names)
    await this.held
    if (this.changeError) throw this.changeError
    const stays = (image: ImageName) =>
      this.busyTags.has(image.tag) || !names.includes(nameOf(image))
    this.imagesFound = { ...this.imagesFound, images: this.imagesFound.images.filter(stays) }
    if (images.some(({ tag }) => this.busyTags.has(tag))) {
      throw dockerError('refused', { message: 'conflict: a container is using it' })
    }
  }

  async removeVolumes(_: TerminalSessionId, names: readonly string[]): Promise<void> {
    this.volumeRemovals.push([...names])
    await this.held
    if (this.changeError) throw this.changeError
    const isBusy = (name: string) => this.busyVolumes.has(name)
    this.volumesFound = this.volumesFound.filter(
      ({ name }) => isBusy(name) || !names.includes(name),
    )
    if (names.some(isBusy)) throw dockerError('refused', { message: 'volume is in use - [8928]' })
  }

  async open(
    _: TerminalSessionId,
    program: ContainerProgram,
    { name }: Pick<Container, 'id' | 'name'>,
    size: TerminalSize,
  ): Promise<TerminalSessionId> {
    if (this.changeError) throw this.changeError
    this.opened.push([program, name])
    this.openedSize = size
    return `${program}-of-${name}`
  }
}
