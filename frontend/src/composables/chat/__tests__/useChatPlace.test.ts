import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { ref } from 'vue'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import type { ChatPlaceChoice } from '../../../stores/chat/useChatStore'
import { useTabAccessStore } from '../../../stores/share/useTabAccessStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useSessionDirectoryStore } from '../../../stores/terminal/useSessionDirectoryStore'
import { useChatPlace } from '../useChatPlace'

beforeEach(() => setActivePinia(createPinia()))

function setUp() {
  const service = new FakeTerminalService()
  const tabs = useTabStore()
  const web = tabs.adopt(service, liveSession('s1', { hostId: 'web', label: 'web-1' }))
  const db = tabs.adopt(service, liveSession('s2', { hostId: 'db', label: 'db-1' }))
  tabs.adopt(service, liveSession('s3'))
  useSessionDirectoryStore().note('s1', '/srv')
  tabs.activate(web)
  const choice = ref<ChatPlaceChoice>('front')
  const allowed = ref<ReadonlySet<string>>(new Set(['web']))
  return { service, tabs, web, db, choice, allowed, place: useChatPlace(choice, allowed) }
}

describe('useChatPlace', () => {
  it('follows the tab in front', () => {
    const { tabs, db, place } = setUp()
    expect(place.current.value).toMatchObject({ name: 'web-1', directory: '/srv', obstacle: null })
    expect(place.address()).toEqual({ hostId: 'web', directory: '/srv' })
    tabs.activate(db)
    expect(place.current.value?.name).toBe('db-1')
  })

  it('stays with the chosen tab until it is closed', async () => {
    const { service, tabs, web, db, choice, place } = setUp()
    choice.value = { tabId: db }
    tabs.activate(web)
    expect(place.current.value?.name).toBe('db-1')
    await tabs.close(service, db)
    expect(place.current.value?.name).toBe('web-1')
  })

  it('offers the chosen tab to the agent, and none when none is chosen', async () => {
    const { web, db, tabs, choice, place } = setUp()
    const share = new FakeShareService()
    choice.value = { tabId: db }
    tabs.activate(web)
    await place.offer(share)
    choice.value = 'none'
    await place.offer(share)
    expect(share.shown).toEqual(['s2'])
  })

  it('goes on when the tab cannot be offered', async () => {
    const share = new FakeShareService()
    share.error = new Error('gone')
    await expect(setUp().place.offer(share)).resolves.toBeUndefined()
  })

  it('can send the agent nowhere', () => {
    const { choice, place } = setUp()
    choice.value = 'none'
    expect(place.current.value).toBeNull()
    expect(place.address()).toEqual({ hostId: '', directory: '' })
  })

  it('respects a tab the user keeps private', async () => {
    const { place } = setUp()
    await useTabAccessStore().setPrivate(new FakeShareService(), 's1', true)
    expect(place.current.value?.obstacle).toBe('private')
  })

  it('says why the agent cannot work in a tab', () => {
    const { service, place } = setUp()
    expect(place.options.value.map(({ name, obstacle }) => [name, obstacle])).toEqual([
      ['web-1', null],
      ['db-1', 'notAllowed'],
      ['root@10.0.0.1', 'notSaved'],
    ])
    service.end('exited', 's1')
    expect(place.current.value?.obstacle).toBe('ended')
  })
})
