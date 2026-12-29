import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeUpdateService } from '../../../services/update/__tests__/FakeUpdateService'
import { useUpdateStore } from '../useUpdateStore'

beforeEach(() => setActivePinia(createPinia()))

test('every place shares one update, also after the first one left', () => {
  const service = new FakeUpdateService()
  const store = useUpdateStore()
  const first = effectScope()
  const update = first.run(() => store.updateOf(service))
  first.stop()
  expect(store.updateOf(service)).toBe(update)
  expect(service.listening).toBe(1)
})
