import type { DockerService } from '../../services/docker/dockerService'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useDockerPanelStore } from '../../stores/docker/useDockerPanelStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useTerminalSizeStore } from '../../stores/terminal/useTerminalSizeStore'
import type { Container, ContainerProgram } from '../../types/docker/docker'
import type { SessionTab } from '../../types/tabs/tab'
import { coveringChat } from '../chat/useSessionReveal'
import { useAwaitedTab } from '../tabs/useAwaitedTab'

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
  const tabs = useTabStore()
  const panel = useDockerPanelStore()
  const sizes = useTerminalSizeStore()
  const awaitTab = useAwaitedTab(target)
  return async (program, container) => {
    const isStillAwaited = awaitTab()
    const { sessionId: beside, hostId, label, address, port, user } = tab()
    const sessionId = await docker.open(beside, program, container, sizes.latest)
    const tabId = tabs.adopt(terminal, {
      ...{ sessionId, hostId, label, address, port, user, opener: 'user' },
      program: { kind: `docker-${program}`, name: container.name },
    })
    if (!isStillAwaited()) return
    tabs.activate(tabId)
    // The panel would cover what was asked for.
    if (target.matchMedia(coveringChat).matches) panel.close()
  }
}
