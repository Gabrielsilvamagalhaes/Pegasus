import type { InjectionKey } from 'vue'
import type {
  Container,
  ContainerAction,
  ContainerProgram,
  DockerImages,
  DockerNetwork,
  DockerOverview,
  DockerSwarm,
  DockerUsage,
  DockerVolume,
  ImageName,
} from '../../types/docker/docker'
import type { TerminalSessionId, TerminalSize } from '../../types/terminal/terminal'

/**
 * The Docker engine of the server of a session. Every call rejects with an error that
 * `readCallFailure` understands.
 */
export interface DockerService {
  overview(id: TerminalSessionId): Promise<DockerOverview>
  images(id: TerminalSessionId): Promise<DockerImages>
  /** Measures the containers that run, which takes Docker about 2 seconds. */
  usage(id: TerminalSessionId): Promise<DockerUsage>
  volumes(id: TerminalSessionId): Promise<DockerVolume[]>
  networks(id: TerminalSessionId): Promise<DockerNetwork[]>
  swarm(id: TerminalSessionId): Promise<DockerSwarm>
  /**
   * Who may use Docker there and may be acted as with sudo, empty for nobody. It runs nothing
   * as that user.
   */
  otherUser(id: TerminalSessionId): Promise<string>
  /** Runs Docker as `user` on this host from now on, or as the one logged in when empty. */
  useUser(id: TerminalSessionId, user: string): Promise<void>
  /** Settles once Docker did it. */
  change(
    id: TerminalSessionId,
    action: ContainerAction,
    containerIds: readonly string[],
  ): Promise<void>
  /**
   * Settles once Docker removed the images. It forces nothing: one that a container uses stays,
   * and so does a tag that is on another image by now. The others go, and it then rejects with
   * the first reason.
   */
  removeImages(id: TerminalSessionId, images: readonly ImageName[]): Promise<void>
  /**
   * Settles once Docker removed the volumes and the files in them. It forces nothing: one that a
   * container has stays. The others go, and it then rejects with the first reason.
   */
  removeVolumes(id: TerminalSessionId, names: readonly string[]): Promise<void>
  /** Opens a shell or the logs of a container as a session, which no agent can use at first. */
  open(
    id: TerminalSessionId,
    program: ContainerProgram,
    container: Pick<Container, 'id' | 'name'>,
    size: TerminalSize,
  ): Promise<TerminalSessionId>
}

/**
 * Injects the Docker service.
 *
 * @example const service = inject(dockerServiceKey, null)
 */
export const dockerServiceKey: InjectionKey<DockerService> = Symbol('DockerService')
