import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { FakeChatEngineStorage } from '../../../services/chat/__tests__/FakeChatEngineStorage'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import { useChatEngineStore } from '../useChatEngineStore'

beforeEach(() => setActivePinia(createPinia()))

it('goes on with the choice of the last run and keeps the next one', () => {
  const storage = new FakeChatEngineStorage({ model: 'opus', effort: 'high' })
  const engines = useChatEngineStore()
  engines.keepIn(storage)
  expect(engines.engine).toEqual({ model: 'opus', effort: 'high' })
  engines.choose({ model: 'sonnet' })
  engines.keepIn(new FakeChatEngineStorage())
  expect(engines.engine).toEqual({ model: 'sonnet', effort: 'high' })
  expect(storage.saved).toEqual({ model: 'sonnet', effort: 'high' })
})

it('sends the effort only to a model that has it, and remembers it for the others', async () => {
  const engines = useChatEngineStore()
  await engines.load(new FakeChatService())
  engines.choose({ model: 'sonnet', effort: 'high' })
  engines.choose({ model: 'haiku' })
  expect(engines.engine).toEqual({ model: 'haiku', effort: '' })
  engines.choose({ model: 'sonnet' })
  expect(engines.engine).toEqual({ model: 'sonnet', effort: 'high' })
})

it('asks for the models once, and again after a failure', async () => {
  const service = new FakeChatService()
  const engines = useChatEngineStore()
  service.error = new Error('no')
  await engines.load(service)
  expect([engines.models, engines.failure?.detail]).toEqual([[], 'no'])
  service.error = null
  await Promise.all([engines.load(service), engines.load(service)])
  await engines.load(service)
  expect([engines.models.length, engines.failure]).toEqual([4, null])
  expect(service.calls.filter((call) => call === 'models')).toHaveLength(2)
})
