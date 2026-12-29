import { flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { effectScope, shallowRef } from 'vue'
import {
  FakeMonitoringService,
  monitoringError,
  serverRegion,
} from '../../../services/monitoring/__tests__/FakeMonitoringService'
import { useServerRegion } from '../useServerRegion'

const scope = effectScope()
afterEach(() => scope.stop())

test('asks once for each session and keeps the answer when it ends', async () => {
  const service = new FakeMonitoringService()
  const brazil = serverRegion({ country: 'BR', isEstimate: true })
  service.region = brazil
  const session = shallowRef<string | null>('a')
  const region = scope.run(() => useServerRegion(service, () => session.value))
  expect(region?.value).toBeNull()
  await flushPromises()
  expect(region?.value).toEqual(brazil)

  session.value = null
  await flushPromises()
  expect(region?.value).toEqual(brazil)

  service.error = monitoringError('unknown')
  session.value = 'b'
  await flushPromises()
  expect(region?.value).toEqual(brazil)
  expect(service.askedRegions).toEqual(['a', 'b'])
})
