import { expect, test } from 'vitest'
import { usageOf } from '../../../services/docker/__tests__/FakeDockerService'
import { containerMemoryShare, isMemoryAlmostFull, measuredContainers } from '../measuredContainers'

const server = { cores: 4, memory: 1000, countsMemory: true }

function measured(memory: number, limit: number) {
  const usage = { ...server, containers: [usageOf('web', { memory, limit })] }
  const found = measuredContainers(usage).get('id-web')
  if (!found) throw new Error('found no id-web; expected the container that was measured')
  return found
}

test('finds a container with what it shares', () => {
  expect(measured(100, 0).server).toEqual(server)
  expect(measuredContainers(null).size).toBe(0)
})

test.each([
  ['a share of its own limit', 100, 200, 0.5, false],
  ['a share of the server without a limit', 950, 0, 0.95, false],
  ['almost full from 90% of its limit', 180, 200, 0.9, true],
  ['never more than all of it', 210, 200, 1, true],
])('memory is %s', (_, memory, limit, share, isFull) => {
  const container = measured(memory, limit)
  expect(containerMemoryShare(container)).toBe(share)
  expect(isMemoryAlmostFull(container)).toBe(isFull)
})
