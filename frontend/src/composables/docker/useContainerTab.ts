import type { DockerService } from '../../services/docker/dockerService'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useDockerPanelStore } from '../../stores/docker/useDockerPanelStore'
import type { Container, ContainerProgram } from '../../types/docker/docker'
import type { SessionTab } from '../../types/tabs/tab'
import { useProgramTab } from '../tabs/useProgramTab'

/**
 * Opens a shell or the logs of a container in a new tab beside `tab`, and shows it if the
 * user is still waiting for it. Rejects with why it did not open.
 *
 * @example const openTab = useContainerTab(docker, terminal, () => props.tab)
 */
export function useContainerTab(
  docker: DockerService,
  terminal: TerminalService,
  tab: () => SessionTab,
  target: Window = window,
): (program: ContainerProgram, container: Container) => Promise<void> {
  const panel = useDockerPanelStore()
  const openTab = useProgramTab(terminal, { tab, closePanel: () => panel.close() }, target)
  return (program, container) =>
    openTab({ kind: `docker-${program}`, name: container.name }, (beside, size) =>
      docker.open(beside, program, container, size),
    )
}
