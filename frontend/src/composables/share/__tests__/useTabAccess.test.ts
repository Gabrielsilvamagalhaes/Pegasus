import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useTabAccess } from '../useTabAccess'

beforeEach(() => setActivePinia(createPinia()))

function follow(service: FakeShareService) {
  const tabs = useTabStore()
  const id = tabs.adopt(new FakeTerminalService(), liveSession('mine'))
  const find = () => {
    const tab = tabs.tabs.find(({ tabId }) => tabId === id)
    if (!tab) throw new Error(`missing tab ${id}; expected it to be open`)
    return tab
  }
  const choice = effectScope().run(() => useTabAccess(service, find))
  if (!choice) throw new Error('scope returned nothing; expected the choice of the tab')
  return { tabs, id, choice }
}

test('asks once the tab is on screen, and again after the hosts changed', async () => {
  const service = new FakeShareService({ mine: 'out_of_reach' })
  const { tabs, id, choice } = follow(service)
  service.accesses = { mine: 'open' }
  await flushPromises()
  expect(choice.access.value).toBe('out_of_reach')
  tabs.activate(id)
  await flushPromises()
  expect(choice.access.value).toBe('open')
  service.accesses = { mine: 'out_of_reach' }
  useHostStore().hosts = []
  await flushPromises()
  expect(choice.access.value).toBe('out_of_reach')
})

test('an answer that did not come offers nothing', async () => {
  const service = new FakeShareService()
  service.error = new Error('closing')
  const { tabs, id, choice } = follow(service)
  tabs.activate(id)
  await flushPromises()
  expect(choice.access.value).toBe('out_of_reach')
  expect(choice.failure.value).toBeNull()
})
