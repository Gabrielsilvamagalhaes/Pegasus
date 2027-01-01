import { expect, test } from 'vitest'
import { historyDays, runsWith } from '../historyDays'
import { rememberedRun } from './FakeQueryBookService'

const at = (month: number, day: number, hour: number) =>
  new Date(2027, month - 1, day, hour).getTime()

test('groups what ran by day, also over the start of a year', () => {
  const times = [at(1, 1, 9), at(1, 1, 0), at(0, 31, 23), at(0, 30, 23), at(0, 30, 1)]
  const runs = times.map((ranAt, id) => rememberedRun({ id, ranAt }))

  const days = historyDays(runs, at(1, 1, 12))

  expect(days.map(({ kind, runs: ofDay }) => [kind, ofDay.map(({ id }) => id)])).toEqual([
    ['today', [0, 1]],
    ['yesterday', [2]],
    ['earlier', [3, 4]],
  ])
  expect(days[2]?.start).toBe(at(0, 30, 0))
})

test('has no days without queries', () => {
  expect(historyDays([], 0)).toEqual([])
})

test('finds a text in the query, its database and its error', () => {
  const runs = [
    rememberedRun({ id: 1, text: 'SELECT * FROM Orders' }),
    rememberedRun({ id: 2, database: 'orders_old' }),
    rememberedRun({ id: 3, message: "Table 'shop.orders' doesn't exist" }),
    rememberedRun({ id: 4 }),
  ]
  expect(runsWith(runs, ' ORDERS ').map(({ id }) => id)).toEqual([1, 2, 3])
  expect(runsWith(runs, ' ')).toHaveLength(4)
})
