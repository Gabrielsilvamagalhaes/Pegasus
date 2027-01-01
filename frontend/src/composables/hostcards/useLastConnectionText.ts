import { useI18n } from 'vue-i18n'
import { lastConnectionAge } from './lastConnectionAge'

/** From this many days on, a day without its year could be taken for the next one. */
const daysOfOneYear = 300

/** As "Dec 11", with the year when it is long ago. */
function dayOf(at: number, daysAgo: number): string {
  const year = daysAgo < daysOfOneYear ? undefined : 'numeric'
  return new Date(at).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year })
}

/**
 * Returns a function that tells how long ago the user connected. Both times are in
 * milliseconds since 1970.
 *
 * @example const textOf = useLastConnectionText(); textOf(at, now) // 'Last connected 2 hours ago'
 */
export function useLastConnectionText(): (at: number, now: number) => string {
  const { t } = useI18n()
  return (at, now) => {
    const { unit, count } = lastConnectionAge(at, now)
    return t(`hostcards.last.${unit}`, { count, day: dayOf(at, count) }, count)
  }
}
