import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { lastTab } from '../../../services/lasttabs/__tests__/lastTabFixtures'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useShownTab } from '../useShownTab'

beforeEach(() => setActivePinia(createPinia()))

test('says what is on screen at first, and after each change', async () => {
  const sharing = new FakeShareService()
  const terminal = new FakeTerminalService()
  const tabs = useTabStore()
  effectScope().run(() => useShownTab(sharing))
  const first = tabs.adopt(terminal, liveSession('first'))
  tabs.adopt(terminal, liveSession('hidden'))
  await flushPromises()
  tabs.activate(first)
  await flushPromises()
  tabs.replaceSession(terminal, first, liveSession('again'))
  await flushPromises()
  tabs.showNewConnection()
  await flushPromises()
  tabs.activate(tabs.addWaiting(lastTab('a')))
  await flushPromises()
  // A tab that waits to be connected has no session to name.
  expect(sharing.shown).toEqual([null, 'first', 'again', null])
})
