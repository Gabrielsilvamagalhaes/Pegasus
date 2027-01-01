import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope, ref } from 'vue'
import {
  FakeUpdateService,
  updateState,
} from '../../../services/update/__tests__/FakeUpdateService'
import { useUpdate } from '../useUpdate'
import { useUpdateToast } from '../useUpdateToast'

test('what an update brought and the next offer are put off apart', async () => {
  const service = new FakeUpdateService(updateState({ updated: true }))
  const isReading = ref(false)
  const toast = effectScope().run(() => useUpdateToast(useUpdate(service), isReading))
  if (!toast) throw new Error('the scope returned nothing')
  expect(toast.kind.value).toBeNull()
  await flushPromises()
  expect(toast.kind.value).toBe('updated')
  isReading.value = true
  expect(toast.kind.value).toBeNull()
  isReading.value = false
  toast.putOff()
  expect(toast.kind.value).toBeNull()
  service.become({ available: '0.2.0' })
  await flushPromises()
  expect(toast.kind.value).toBe('available')
  toast.putOff()
  expect(toast.kind.value).toBeNull()
  toast.isOfferPutOff.value = false
  expect(toast.kind.value).toBe('available')
})
