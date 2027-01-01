import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { effectScope } from 'vue'
import {
  FakeServerAlertService,
  serverAlert,
} from '../../../services/serveralert/__tests__/FakeServerAlertService'
import { useServerAlerts } from '../useServerAlerts'

test('follows the alerts, and keeps the last ones when they cannot be read', async () => {
  const service = new FakeServerAlertService([serverAlert()])
  const scope = effectScope()
  const alerts = scope.run(() => useServerAlerts(service))
  await flushPromises()
  expect(alerts?.value).toHaveLength(1)
  service.error = new Error('gone')
  service.become([])
  await flushPromises()
  expect(alerts?.value).toHaveLength(1)
  service.error = null
  service.become([])
  await flushPromises()
  expect(alerts?.value).toHaveLength(0)
  scope.stop()
  service.become([serverAlert()])
  await flushPromises()
  expect(alerts?.value).toHaveLength(0)
})
