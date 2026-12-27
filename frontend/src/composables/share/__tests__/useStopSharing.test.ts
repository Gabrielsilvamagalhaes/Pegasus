import { expect, test } from 'vitest'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { useStopSharing } from '../useStopSharing'

test('a second click during the first sends nothing, and a failure can be tried again', async () => {
  const service = new FakeShareService()
  const { stop, stopping, failure } = useStopSharing(service, 'mine')
  await Promise.all([stop(), stop()])
  expect(service.calls).toEqual(['stop mine'])
  service.error = new Error('x', { cause: { code: 'share.unknown', detail: 'x' } })
  await stop()
  expect(failure.value?.code).toBe('share.unknown')
  expect(stopping.value).toBe(false)
  service.error = null
  await stop()
  expect(failure.value).toBeNull()
})
