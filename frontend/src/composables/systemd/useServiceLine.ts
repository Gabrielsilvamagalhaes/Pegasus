import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import type { ServiceAction, SystemdUnit } from '../../types/systemd/systemd'
import type { ServiceCrash } from './useServiceActions'

const megabyte = 1024 ** 2

/** Parts of a megabyte say nothing about a service. */
function memoryText(bytes: number): string {
  if (bytes >= 1024 * megabyte) return longSize(bytes)
  return `${Math.max(1, Math.round(bytes / megabyte))} MB`
}

function timeUnit(seconds: number): { unit: string; count: number } {
  if (seconds < 60) return { unit: 'seconds', count: Math.max(1, seconds) }
  if (seconds < 3600) return { unit: 'minutes', count: Math.floor(seconds / 60) }
  if (seconds < 86_400) return { unit: 'hours', count: Math.floor(seconds / 3600) }
  return { unit: 'days', count: Math.floor(seconds / 86_400) }
}

/**
 * Returns a function that says in one line how a service is: what it does because the user
 * asked, how it failed right after that, or its state and since when.
 *
 * @example const lineOf = useServiceLine(); lineOf(nginx) // 'Running for 6 days, 22 MB'
 */
export function useServiceLine(): (
  service: SystemdUnit,
  working?: ServiceAction,
  crash?: ServiceCrash,
) => string {
  const { t } = useI18n()

  function stateLine({ state, secondsAgo, memoryBytes, tries }: SystemdUnit): string {
    if (secondsAgo < 0) return t(`systemd.line.${state}`)
    const { unit, count } = timeUnit(secondsAgo)
    const time = t(`systemd.time.${unit}`, count)
    const line = t(`systemd.lineSince.${state}`, { time })
    if (state === 'running' && memoryBytes) {
      return t('systemd.withMemory', { line, memory: memoryText(memoryBytes) })
    }
    return state === 'failed' && tries > 1 ? t('systemd.withTries', { line, tries }) : line
  }

  return (service, working, crash) => {
    if (working) return t(`systemd.working.${working}`)
    if (crash) return t(`systemd.crash.${crash.action}`, crash.seconds)
    return stateLine(service)
  }
}
