import { expect, test } from 'vitest'
import { FakeShareService, shareAgent } from '../../../services/share/__tests__/FakeShareService'
import { useShareOffer } from '../useShareOffer'

test('chooses the only agent, and none among more', async () => {
  const service = new FakeShareService()
  const offer = useShareOffer(service, 'mine')
  expect(offer.canShare.value).toBe(false)
  await offer.load()
  expect(offer.chosen.value).toBe('agent-a')
  service.agents = [shareAgent('one'), shareAgent('two')]
  await offer.load()
  expect(offer.chosen.value).toBe('')
  expect(await offer.share()).toBe(false)
  expect(service.calls).toEqual([])
})

test('a second click during the first shares once', async () => {
  const service = new FakeShareService()
  const offer = useShareOffer(service, 'mine')
  await offer.load()
  expect(await Promise.all([offer.share(), offer.share()])).toEqual([true, false])
  expect(service.calls).toEqual(['share mine with agent-a'])
})

test('an agent that left has to be chosen anew', async () => {
  const service = new FakeShareService()
  const offer = useShareOffer(service, 'mine')
  await offer.load()
  service.error = new Error('x', { cause: { code: 'share.agent_gone', detail: 'x' } })
  service.agents = [shareAgent('one'), shareAgent('two')]
  const shared = offer.share()
  service.error = null
  expect(await shared).toBe(false)
  expect(offer.failure.value?.code).toBe('share.agent_gone')
  expect([offer.agents.value?.length, offer.chosen.value]).toEqual([2, ''])
})
