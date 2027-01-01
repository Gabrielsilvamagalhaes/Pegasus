import { onScopeDispose, type ShallowRef, shallowRef, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DockerService } from '../../services/docker/dockerService'
import type { DockerUsage } from '../../types/docker/docker'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** From the start of one measurement to the next, in milliseconds. */
export const usagePace = 5000
/** The least time that Docker rests between two, on a server where one takes long. */
const shortestPause = 1000

/** What the containers use, as last measured. */
export interface ContainerUsageReadings {
  /** Null until the first answer and after a failure: old numbers would look like new ones. */
  usage: ShallowRef<DockerUsage | null>
  /** Why the last try failed. The next one follows all the same. */
  failure: ShallowRef<CallFailure | null>
}

/**
 * Measures the containers again and again over the session that `sessionId` names, one
 * measurement at a time, until the scope ends. While it names none, nothing is measured.
 *
 * @example const { usage } = useContainerUsage(service, () => (isShown.value ? id : null))
 */
export function useContainerUsage(
  service: DockerService,
  sessionId: () => TerminalSessionId | null,
): ContainerUsageReadings {
  const usage = shallowRef<DockerUsage | null>(null)
  const failure = shallowRef<CallFailure | null>(null)
  let timer: ReturnType<typeof setTimeout> | undefined
  // The answer to a question of an earlier round counts no more.
  let round = 0

  function settle(asked: number, found: DockerUsage | null, why: CallFailure | null): void {
    if (asked !== round) return
    usage.value = found
    failure.value = why
  }

  async function measure(id: TerminalSessionId, asked: number): Promise<void> {
    const startedAt = Date.now()
    try {
      settle(asked, await service.usage(id), null)
    } catch (error) {
      settle(asked, null, readCallFailure(error))
    }
    if (asked !== round) return
    const pause = Math.max(shortestPause, usagePace - (Date.now() - startedAt))
    timer = setTimeout(() => void measure(id, asked), pause)
  }

  function stop(): void {
    round += 1
    clearTimeout(timer)
  }

  watch(
    sessionId,
    (id) => {
      stop()
      if (id) void measure(id, round)
    },
    { immediate: true },
  )
  onScopeDispose(stop)
  return { usage, failure }
}
