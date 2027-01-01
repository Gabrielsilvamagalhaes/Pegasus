import { flushPromises } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import { useEarlierChats } from '../useEarlierChats'

it('reads the earlier chats and drops a deleted one', async () => {
  const service = new FakeChatService()
  service.summaries = ['a', 'b'].map((id) => ({ id, title: id, updatedAt: 1, agents: 1 }))
  const { chats, drop } = useEarlierChats(service)
  expect(chats.value).toBeNull()
  await flushPromises()
  drop('a')
  expect(chats.value?.map(({ id }) => id)).toEqual(['b'])
})

it('says why they cannot be read', async () => {
  const service = new FakeChatService()
  service.error = new Error('disk full')
  const { chats, failure } = useEarlierChats(service)
  await flushPromises()
  expect([chats.value, failure.value?.detail]).toEqual([null, 'disk full'])
})
