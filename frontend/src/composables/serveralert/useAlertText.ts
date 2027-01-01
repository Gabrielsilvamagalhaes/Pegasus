import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import type { ServerAlert } from '../../types/serveralert/serverAlert'

/** The words for alerts. */
export interface AlertText {
  /** A few words, such as "/srv is 93% full". */
  short(alert: ServerAlert): string
  /** The same for all alerts of a server, or empty without one. */
  line(alerts: readonly ServerAlert[]): string
  /** A sentence with the limit. */
  what(alert: ServerAlert): string
  /** What else is known: the room that is left, and since when. */
  more(alert: ServerAlert): string
}

const clock = { hour: '2-digit', minute: '2-digit' } as const

/** A server can be above its limit for days: then the time alone would mislead. */
function sinceText(since: number): string {
  const moment = new Date(since)
  const isToday = moment.toDateString() === new Date().toDateString()
  const day = isToday ? {} : ({ month: 'short', day: 'numeric' } as const)
  return moment.toLocaleString(undefined, { ...day, ...clock })
}

/**
 * Puts alerts into words.
 *
 * @example const { short } = useAlertText()
 */
export function useAlertText(): AlertText {
  const { t } = useI18n()
  const params = ({ mountedOn, percent, limit }: ServerAlert) => ({
    place: shownText(mountedOn),
    percent,
    limit,
  })
  const short = (alert: ServerAlert) => t(`serveralert.short.${alert.metric}`, params(alert))
  return {
    short,
    line: ([first, ...others]) => {
      if (!first) return ''
      return others.length ? t('serveralert.count', others.length + 1) : short(first)
    },
    what: (alert) => t(`serveralert.what.${alert.metric}`, params(alert)),
    more: ({ metric, free, since }) => {
      const sinceWhen = t('serveralert.since', { time: sinceText(since) })
      if (metric !== 'storage') return sinceWhen
      return `${t('serveralert.free', { size: longSize(free) })} ${sinceWhen}`
    },
  }
}
