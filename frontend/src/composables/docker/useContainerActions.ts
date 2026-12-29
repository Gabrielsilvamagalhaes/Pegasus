import { reactive, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DockerService } from '../../services/docker/dockerService'
import type { Container, ContainerAction, ContainerProgram } from '../../types/docker/docker'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** What the user asked for and Docker did not do. */
export interface ContainerActionFailure {
  asked: ContainerAction | ContainerProgram
  /** The container or the project. */
  name: string
  failure: CallFailure
}

/** What containers are doing because the user asked, and what went wrong. */
export interface ContainerActions {
  /** By the ID of the container. */
  working: ReadonlyMap<string, ContainerAction>
  failed: ShallowRef<ContainerActionFailure | null>
  /** Changes containers at once. Whoever calls it asked the user first if it stops something. */
  change(action: ContainerAction, containers: readonly Container[], name: string): Promise<void>
  /** Opens a shell or the logs in a tab. */
  open(program: ContainerProgram, container: Container): Promise<void>
}

/** What the actions need from the panel. */
export interface ContainerActionsContext {
  sessionId(): TerminalSessionId
  /** Reads the containers again. */
  refresh(): Promise<void>
  openTab(program: ContainerProgram, container: Container): Promise<void>
}

/**
 * Runs what the user asks of containers and says how it goes.
 *
 * @example const { change, working } = useContainerActions(service, { sessionId, refresh, openTab })
 */
export function useContainerActions(
  service: DockerService,
  { sessionId, refresh, openTab }: ContainerActionsContext,
): ContainerActions {
  const working = reactive(new Map<string, ContainerAction>())
  const failed = shallowRef<ContainerActionFailure | null>(null)

  async function attempt(
    asked: ContainerActionFailure['asked'],
    name: string,
    run: () => Promise<void>,
  ): Promise<void> {
    failed.value = null
    try {
      await run()
    } catch (error) {
      failed.value = { asked, name, failure: readCallFailure(error) }
    }
  }

  async function change(
    action: ContainerAction,
    containers: readonly Container[],
    name: string,
  ): Promise<void> {
    const ids = containers.map(({ id }) => id).filter((id) => !working.has(id))
    if (!ids.length) return
    for (const id of ids) working.set(id, action)
    await attempt(action, name, () => service.change(sessionId(), action, ids))
    // Also after a failure: Docker may have done a part of it.
    await refresh()
    for (const id of ids) working.delete(id)
  }

  return {
    working,
    failed,
    change,
    open: (program, container) =>
      attempt(program, container.name, () => openTab(program, container)),
  }
}
