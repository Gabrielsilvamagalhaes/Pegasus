import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useSplitStore } from '../../../stores/tabs/useSplitStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useNewPaneLayer } from '../useNewPaneLayer'

beforeEach(() => setActivePinia(createPinia()))

test('a host that connects lies over the new pane that waits for it', () => {
  const hosts = useHostStore()
  const split = useSplitStore()
  const tabs = useTabStore()
  const place = useNewPaneLayer()
  tabs.activate(tabs.adopt(new FakeTerminalService(), liveSession('a')))
  hosts.requestConnect({ id: 'host-1', name: 'prod' } as Parameters<typeof hosts.requestConnect>[0])
  // Without a new pane it takes the whole workspace.
  expect(place.value).toBeNull()
  split.openNewPane()
  expect(place.value?.left).toBe('50%')
  split.isNarrow = true
  expect(place.value).toBeNull()
})
