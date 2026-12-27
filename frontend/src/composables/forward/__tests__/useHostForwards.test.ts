import { expect, test } from 'vitest'
import { FakeForwardService } from '../../../services/forward/__tests__/FakeForwardService'
import type { ForwardStatus } from '../../../types/forward/forward'
import { useHostForwards } from '../useHostForwards'

const details = { label: 'db', localPort: 1, remoteHost: 'db', remotePort: 2 }

function hostForwards() {
  const service = new FakeForwardService()
  const applied: ForwardStatus[] = []
  const store = { apply: (status: ForwardStatus) => void applied.push(status) }
  return { service, applied, list: useHostForwards(service, store, 'h') }
}

test('creates, updates and removes, keeping the list current', async () => {
  const { list } = hostForwards()
  await list.save(null, details)
  await list.save('created-1', { ...details, label: 'web' })
  expect(list.forwards.value.map((forward) => forward.label)).toEqual(['web'])
  await list.remove('created-1')
  expect(list.forwards.value).toEqual([])
})

test('puts a failed start on the forward and other failures on the list', async () => {
  const { service, applied, list } = hostForwards()
  const cause = { code: 'forward.port_in_use', detail: 'busy', params: { port: '1' } }
  service.error = new Error('busy', { cause })
  await list.start('f')
  expect(applied).toEqual([
    { forwardId: 'f', state: 'failed', code: 'forward.port_in_use', params: { port: '1' } },
  ])
  expect(list.failure.value).toBeNull()
  await list.stop('f')
  expect(list.failure.value?.code).toBe('forward.port_in_use')
  await list.load()
  await expect(list.save(null, details)).rejects.toThrow('busy')
})
