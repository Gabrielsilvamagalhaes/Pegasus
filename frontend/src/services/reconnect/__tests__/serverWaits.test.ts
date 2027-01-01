import { expect, test } from 'vitest'
import { offlineCheckWait, retryPatience, waitAfter } from '../retrySchedule'
import { ServerWaits } from '../serverWaits'

test('waits longer after each try, up to half a minute', () => {
  expect([1, 2, 3, 4, 5, 60].map(waitAfter)).toEqual([2000, 5000, 10000, 20000, 30000, 30000])
})

test('tries a server at once and then after each wait', () => {
  const waits = new ServerWaits()
  waits.begin('web', 1000)
  expect(waits.due(1000)).toEqual(['web'])
  waits.noteAsking('web')
  expect(waits.due(1000)).toEqual([])
  expect(waits.nextTry('web', 1000)).toBeNull()
  waits.noteSilence('web', 4000, true)
  expect(waits.nextTry('web', 4000)).toBe(6000)
  expect(waits.due(5999)).toEqual([])
  waits.noteSilence('web', 6000, true)
  expect(waits.nextTry('web', 6000)).toBe(11000)
})

test('starts from the shortest wait again once the server answered or the network is back', () => {
  const waits = new ServerWaits()
  waits.begin('web', 0)
  for (let tries = 0; tries < 5; tries++) waits.noteSilence('web', 0, true)
  waits.beginAll(100)
  waits.noteSilence('web', 100, true)
  expect(waits.nextTry('web', 100)).toBe(2100)
  waits.noteAnswer('web', 200)
  expect(waits.due(200)).toEqual(['web'])
})

test('does not hurry without a network, and does not believe that for ever', () => {
  const waits = new ServerWaits()
  waits.begin('web', 0)
  waits.holdAll(0)
  expect(waits.nextTry('web', 0)).toBe(offlineCheckWait)
  waits.noteSilence('web', offlineCheckWait, false)
  expect(waits.nextTry('web', offlineCheckWait)).toBe(2 * offlineCheckWait)
})

test('tells who was silent for too long, but not in the middle of a try', () => {
  const waits = new ServerWaits()
  waits.begin('web', 0)
  expect(waits.spendPatience(retryPatience - 1)).toEqual([])
  waits.noteAsking('web')
  expect(waits.spendPatience(1)).toEqual([])
  waits.noteSilence('web', 0, true)
  expect(waits.spendPatience(0)).toEqual(['web'])
})

test('forgets a server that no tab waits for', () => {
  const waits = new ServerWaits()
  waits.begin('web', 0)
  waits.begin('db', 0)
  waits.keepOnly(new Set(['db']))
  expect(waits.due(0)).toEqual(['db'])
})
