import { type ComputedRef, computed, onScopeDispose, reactive } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ServerPortsService } from '../../services/serverports/serverPortsService'
import type { LinkOpener } from '../../services/window/linkOpener'
import type { OpenPort, ServerPort } from '../../types/serverports/serverPort'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import { useDockerRead } from '../docker/useDockerRead'
import { openPortPage } from './openPortAddress'

/** A port that did not open, or whose page did not. */
export interface PortFailure {
  port: ServerPort
  failure: CallFailure
}

/** The open ports of a server, and what the user can do to its ports. */
export interface ServerPorts {
  opened: ComputedRef<readonly OpenPort[]>
  failures: ComputedRef<readonly PortFailure[]>
  openedOf(port: ServerPort): OpenPort | undefined
  failureOf(port: ServerPort): CallFailure | undefined
  isOpening(port: ServerPort): boolean
  /** Opens a port here and, if it is a web page, the browser on it. */
  open(port: ServerPort): Promise<void>
  close(port: OpenPort): Promise<void>
  dismiss(port: ServerPort): void
}

const placeOf = ({ address, port }: ServerPort) => `${address} ${port}`

/**
 * Follows the open ports of the server of a session and opens more.
 *
 * @example const ports = useServerPorts(service, links, () => props.tab.sessionId)
 */
export function useServerPorts(
  service: ServerPortsService,
  links: LinkOpener | null,
  sessionId: () => TerminalSessionId,
): ServerPorts {
  const { value, read } = useDockerRead(() => service.opened(sessionId()), [sessionId])
  const opened = computed(() => value.value ?? [])
  const opening = reactive(new Set<string>())
  const failed = reactive(new Map<string, PortFailure>())
  onScopeDispose(service.onChanged(read))

  async function openPage(port: OpenPort): Promise<void> {
    const page = openPortPage(port)
    if (!page) return
    try {
      await links?.open(page)
    } catch (error) {
      // The port is open all the same, and its address is on the screen.
      const failure = { ...readCallFailure(error), code: 'serverports.no_browser' }
      failed.set(placeOf(port), { port, failure })
    }
  }

  async function open(port: ServerPort): Promise<void> {
    const place = placeOf(port)
    if (opening.has(place)) return
    opening.add(place)
    failed.delete(place)
    try {
      await openPage(await service.open(sessionId(), port))
    } catch (error) {
      failed.set(place, { port, failure: readCallFailure(error) })
    } finally {
      opening.delete(place)
    }
  }

  return {
    opened,
    failures: computed(() => [...failed.values()]),
    openedOf: (port) => opened.value.find((one) => placeOf(one) === placeOf(port)),
    failureOf: (port) => failed.get(placeOf(port))?.failure,
    isOpening: (port) => opening.has(placeOf(port)),
    open,
    close: (port) => service.close(port.id),
    dismiss: (port) => {
      failed.delete(placeOf(port))
    },
  }
}
