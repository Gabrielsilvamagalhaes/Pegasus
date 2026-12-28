import { expect, test } from 'vitest'
import { updateState } from '../../../services/update/__tests__/FakeUpdateService'
import { downloadedPercent, megabytes } from '../updateProgress'

test.each([
  [0, 0, 0],
  [0, 10, 0],
  [999, 1000, 99],
  [1000, 1000, 100],
])('%i of %i bytes is %i percent', (receivedBytes, sizeBytes, percent) => {
  expect(downloadedPercent(updateState({ receivedBytes, sizeBytes }))).toBe(percent)
})

test('writes a size in megabytes', () => {
  expect(megabytes(10_647_022)).toBe('10.6')
  expect(megabytes(0)).toBe('0.0')
})
