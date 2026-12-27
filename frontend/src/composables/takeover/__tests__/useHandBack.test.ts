import { expect, test } from 'vitest'
import { FakeTakeoverService } from '../../../services/takeover/__tests__/FakeTakeoverService'
import { useHandBack } from '../useHandBack'

test('a second click during the first sends nothing', async () => {
  const service = new FakeTakeoverService()
  const { handBack } = useHandBack(service, 'agents')
  await Promise.all([handBack(), handBack()])
  expect(service.handedBack).toEqual(['agents'])
})

test('a hand-back that failed is explained and can be tried again', async () => {
  const service = new FakeTakeoverService()
  service.error = new Error('x', { cause: { code: 'takeover.no_agent', detail: 'gone' } })
  const { handBack, handingBack, failure } = useHandBack(service, 'agents')
  await handBack()
  expect(failure.value?.code).toBe('takeover.no_agent')
  expect(handingBack.value).toBe(false)
  service.error = null
  await handBack()
  expect(failure.value).toBeNull()
  expect(service.handedBack).toEqual(['agents'])
})
