import { useI18n } from 'vue-i18n'

const clock = { hour: '2-digit', minute: '2-digit' } as const

/**
 * Returns a function that tells when something was: the time alone for today, else with
 * the day.
 *
 * @example const momentOf = useMomentText(); momentOf(change.at) // 'today at 14:36'
 */
export function useMomentText(): (at: number) => string {
  const { t } = useI18n()
  return (at) => {
    const moment = new Date(at)
    const time = moment.toLocaleTimeString(undefined, clock)
    if (moment.toDateString() === new Date().toDateString()) {
      return t('agentchanges.today', { time })
    }
    const day = moment.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
    return t('agentchanges.onDay', { day, time })
  }
}
