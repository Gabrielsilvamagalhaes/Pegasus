import { useI18n } from 'vue-i18n'
import type { ServerSystem } from '../../types/monitoring/monitoring'

const units = [
  { name: 'days', seconds: 86_400 },
  { name: 'hours', seconds: 3600 },
  { name: 'minutes', seconds: 60 },
] as const

/**
 * Returns a function that says what runs on a server and since when, in the largest unit
 * that fits.
 *
 * @example const systemText = useSystemText(); systemText(reading.system)
 */
export function useSystemText(): (system: ServerSystem) => string {
  const { t } = useI18n()
  return ({ name, kernel, architecture, uptime }) => {
    const unit = units.find(({ seconds }) => uptime >= seconds) ?? units[2]
    const since = t(`monitoring.uptime.${unit.name}`, Math.floor(uptime / unit.seconds))
    return `${t('monitoring.system', { name, kernel, architecture })} ${since}`
  }
}
