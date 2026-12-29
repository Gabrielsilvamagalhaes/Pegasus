import { expect, test } from 'vitest'
import { serverReading } from '../../../services/monitoring/__tests__/FakeMonitoringService'
import { cpuShare, memoryShare, usageSpan, withPoint } from '../usage'

const { cpu, memory } = serverReading()

test.each([
  ['half busy', { ...cpu, busy: 150, total: 1100 }, 0.5],
  ['idle', { ...cpu, total: 1100 }, 0],
  ['read twice at once', cpu, null],
  ['restarted in between', { ...cpu, busy: 1, total: 10 }, null],
])('a CPU that was %s', (_, now, share) => {
  expect(cpuShare(cpu, now)).toBe(share)
})

test('one reading does not tell how busy a CPU is', () => {
  expect(cpuShare(null, cpu)).toBeNull()
})

test('memory in use is what is not available', () => {
  expect(memoryShare(memory)).toBe(0.25)
})

test('points older than the chart are left out', () => {
  const points = [
    { at: 0, share: 0.1 },
    { at: 1000, share: 0.2 },
  ]
  const added = withPoint(points, { at: usageSpan + 1000, share: 0.3 })
  expect(added.map(({ share }) => share)).toEqual([0.2, 0.3])
})
