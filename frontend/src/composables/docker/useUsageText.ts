import { useI18n } from 'vue-i18n'
import { roundSize } from '../../services/files/fileSize'
import {
  containerMemoryShare,
  isMemoryAlmostFull,
  type MeasuredContainer,
} from './measuredContainers'

/** What containers use, in words. */
export interface UsageText {
  cpu(container: MeasuredContainer): string
  memory(container: MeasuredContainer): string
  /** In a sentence, with what it is a part of. */
  cpuDetail(container: MeasuredContainer): string
  memoryDetail(container: MeasuredContainer): string
  /** What several use together, empty for none. */
  project(containers: readonly MeasuredContainer[]): string
}

/** With a fraction below 10%, where most containers are. */
function percentText(share: number): string {
  const percent = share * 100
  return `${percent < 9.95 ? percent.toFixed(1) : Math.round(percent)}%`
}

const sumOf = (numbers: readonly number[]) => numbers.reduce((sum, one) => sum + one, 0)

/**
 * Writes what containers use.
 *
 * @example const { cpu, memory } = useUsageText()
 */
export function useUsageText(): UsageText {
  const { t } = useI18n()

  function memory(container: MeasuredContainer): string {
    if (!container.server.countsMemory) return t('docker.usage.notCounted')
    const used = roundSize(container.memory)
    if (!container.limit) return used
    const isFull = isMemoryAlmostFull(container)
    return t('docker.usage.ofLimit', {
      used: isFull ? percentText(containerMemoryShare(container)) : used,
      limit: roundSize(container.limit),
    })
  }

  function cpuDetail({ cpu, server: { cores } }: MeasuredContainer): string {
    const named = { percent: percentText(cpu), used: (cpu * cores).toFixed(2), count: cores }
    return t('docker.usage.cpuDetail', named, cores)
  }

  function memoryDetail(container: MeasuredContainer): string {
    const { limit, server } = container
    if (!server.countsMemory) return t('docker.usage.notCountedDetail')
    return t(limit ? 'docker.usage.limitDetail' : 'docker.usage.serverDetail', {
      used: roundSize(container.memory),
      limit: roundSize(limit),
      total: roundSize(server.memory),
      percent: percentText(containerMemoryShare(container)),
    })
  }

  function project(containers: readonly MeasuredContainer[]): string {
    const [first] = containers
    if (!first) return ''
    return t(first.server.countsMemory ? 'docker.usage.project' : 'docker.usage.projectCpu', {
      cpu: percentText(sumOf(containers.map(({ cpu }) => cpu))),
      memory: roundSize(sumOf(containers.map((container) => container.memory))),
    })
  }

  return { cpu: ({ cpu }) => percentText(cpu), memory, cpuDetail, memoryDetail, project }
}
