import type { InjectionKey } from 'vue'
import type {
  Container,
  ContainerAction,
  ContainerProgram,
  DockerImages,
  DockerNetwork,
  DockerOverview,
  DockerSwarm,
  DockerVolume,
} from '../../types/docker/docker'
import type { TerminalSessionId, TerminalSize } from '../../types/terminal/terminal'

/**
 * The Docker engine of the server of a session. Every call rejects with an error that
 * `readCallFailure` understands.
 */
export interface DockerService {
  overview(id: TerminalSessionId): Promise<DockerOverview>
  images(id: TerminalSessionId): Promise<DockerImages>
  volumes(id: TerminalSessionId): Promise<DockerVolume[]>
  networks(id: TerminalSessionId): Promise<DockerNetwork[]>
  swarm(id: TerminalSessionId): Promise<DockerSwarm>
  /** Settles once Docker did it. */
  change(
    id: TerminalSessionId,
    action: ContainerAction,
    containerIds: readonly string[],
  ): Promise<void>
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
