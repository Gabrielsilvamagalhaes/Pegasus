import { expect, test } from 'vitest'
import { lastConnectionAge } from '../lastConnectionAge'

// In local time, as the days of the user are.
const now = new Date(2027, 0, 15, 10, 30).getTime()
const ago = (minutes: number) => now - minutes * 60_000

test.each([
  ['just now', ago(0.5), { unit: 'now', count: 0 }],
  ['a clock that went back', ago(-5), { unit: 'now', count: 0 }],
  ['a minute', ago(1), { unit: 'minutes', count: 1 }],
  ['under an hour', ago(59), { unit: 'minutes', count: 59 }],
  ['hours, also over midnight', ago(20 * 60), { unit: 'hours', count: 20 }],
  ['the day before', new Date(2027, 0, 14, 8, 0).getTime(), { unit: 'yesterday', count: 1 }],
  [
    'two days by the calendar, under 48 hours',
    new Date(2027, 0, 13, 23, 0).getTime(),
    { unit: 'days', count: 2 },
  ],
  ['two weeks', new Date(2027, 0, 1, 9, 0).getTime(), { unit: 'date', count: 14 }],
])('%s', (_, at, age) => {
  expect(lastConnectionAge(at, now)).toEqual(age)
})
