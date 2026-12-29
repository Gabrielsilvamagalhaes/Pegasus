import { onScopeDispose, type ShallowRef, shallowRef, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { MonitoringService } from '../../services/monitoring/monitoringService'
import type { CpuReading, ServerReading, UsagePoint } from '../../types/monitoring/monitoring'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import { cpuShare, memoryShare, withPoint } from './usage'

/** The time between two readings, in milliseconds. The first two tell how busy the CPU is. */
export const readingPauses = { first: 1000, usual: 5000 } as const

/** What is known of a server, last and over time. */
export interface ServerReadings {
  /** The last one. It stays when the next one fails. */
  reading: ShallowRef<ServerReading | null>
  /** When that was, in milliseconds since 1970. */
  readAt: ShallowRef<number>
  /** Why the last try failed. */
  failure: ShallowRef<CallFailure | null>
  cpu: ShallowRef<UsagePoint[]>
  memory: ShallowRef<UsagePoint[]>
}

/**
 * Reads a server again and again over the session that `sessionId` names, one reading at
 * a time, until the scope ends. While it names none, nothing is read.
 *
 * @example const { reading, cpu } = useServerReadings(service, () => session.value)
 */
export function useServerReadings(
  service: MonitoringService,
  sessionId: () => TerminalSessionId | null,
): ServerReadings {
  const reading = shallowRef<ServerReading | null>(null)
  const readAt = shallowRef(0)
  const failure = shallowRef<CallFailure | null>(null)
  const cpu = shallowRef<UsagePoint[]>([])
  const memory = shallowRef<UsagePoint[]>([])
  let timer: ReturnType<typeof setTimeout> | undefined
  // The answer to a question asked over an earlier session counts no more.
  let round = 0
  // None before the first one over a session: a share over the gap would tell nothing.
  let before: CpuReading | null = null

  function take(now: ServerReading): void {
    const at = Date.now()
    const share = cpuShare(before, now.cpu)
    if (share !== null) cpu.value = withPoint(cpu.value, { at, share })
    memory.value = withPoint(memory.value, { at, share: memoryShare(now.memory) })
    before = now.cpu
    reading.value = now
    readAt.value = at
    failure.value = null
  }

  async function readOn(id: TerminalSessionId, asked: number): Promise<void> {
    const isFirst = before === null
    try {
      const now = await service.readServer(id)
      if (asked === round) take(now)
    } catch (error) {
      if (asked === round) failure.value = readCallFailure(error)
    }
    // Another try would find the same system.
    if (asked !== round || failure.value?.code === 'monitoring.not_linux') return
    const pause = isFirst && !failure.value ? readingPauses.first : readingPauses.usual
    timer = setTimeout(() => void readOn(id, asked), pause)
  }

  function stop(): void {
    round += 1
    clearTimeout(timer)
  }

  watch(
    sessionId,
    (id) => {
      stop()
      failure.value = null
      before = null
      if (id) void readOn(id, round)
    },
    { immediate: true },
  )
  onScopeDispose(stop)
  return { reading, readAt, failure, cpu, memory }
}
