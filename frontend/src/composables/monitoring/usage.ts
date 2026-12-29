import type { CpuReading, MemoryReading, UsagePoint } from '../../types/monitoring/monitoring'

/** How far back the charts go, in milliseconds. */
export const usageSpan = 5 * 60_000

/**
 * How busy the CPU was between two readings, from 0 to 1. Null when that cannot be told:
 * on the first reading, or when the server started over in between.
 *
 * @example cpuShare(before.cpu, now.cpu)
 */
export function cpuShare(before: CpuReading | null, now: CpuReading): number | null {
  if (!before || now.total <= before.total || now.busy < before.busy) return null
  return Math.min(1, (now.busy - before.busy) / (now.total - before.total))
}

/**
 * How much of the memory is in use, from 0 to 1. What the system can take back counts as
 * free.
 *
 * @example memoryShare(reading.memory)
 */
export function memoryShare({ total, available }: MemoryReading): number {
  return (total - available) / total
}

/**
 * Adds a point and leaves out those the chart no longer shows.
 *
 * @example points.value = withPoint(points.value, { at: Date.now(), share: 0.4 })
 */
export function withPoint(points: readonly UsagePoint[], point: UsagePoint): UsagePoint[] {
  return [...points.filter(({ at }) => at >= point.at - usageSpan), point]
}
