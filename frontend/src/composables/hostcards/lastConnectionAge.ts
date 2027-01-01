/** How long ago, in the unit that a person would use. Each has a text in hostcards.json. */
export interface LastConnectionAge {
  unit: 'now' | 'minutes' | 'hours' | 'yesterday' | 'days' | 'date'
  count: number
}

const minute = 60_000
const hour = 60 * minute
const day = 24 * hour
/** From this many days on, the date says more than the count. */
const daysCounted = 14

/** By the calendar. Rounded, because a day with a clock change is not 24 hours long. */
function daysBetween(from: number, to: number): number {
  return Math.round((new Date(to).setHours(0, 0, 0, 0) - new Date(from).setHours(0, 0, 0, 0)) / day)
}

/**
 * Says how long ago the user connected. Both times are in milliseconds since 1970.
 *
 * @example lastConnectionAge(Date.now() - 7_200_000, Date.now()) // { unit: 'hours', count: 2 }
 */
export function lastConnectionAge(at: number, now: number): LastConnectionAge {
  const passed = now - at
  if (passed < minute) return { unit: 'now', count: 0 }
  if (passed < hour) return { unit: 'minutes', count: Math.floor(passed / minute) }
  if (passed < day) return { unit: 'hours', count: Math.floor(passed / hour) }
  const count = daysBetween(at, now)
  if (count === 1) return { unit: 'yesterday', count }
  return { unit: count < daysCounted ? 'days' : 'date', count }
}
