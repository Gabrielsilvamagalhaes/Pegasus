import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import type { ChatAgentsStatus } from '../../../types/chatagents/chatAgent'
import { useChatAgentsStore } from '../useChatAgentsStore'

beforeEach(() => setActivePinia(createPinia()))

test('follows the agents after the component that asked first is gone', async () => {
  const service = new FakeChatAgentsService(new FakeChatService())
  const first = effectScope()
  const status = first.run(() => useChatAgentsStore().statusOf(service))
  first.stop()
  service.change({ agents: [chatAgent(1), chatAgent(2)] })
  await flushPromises()
  expect(status?.value?.agents).toHaveLength(2)
  expect(useChatAgentsStore().statusOf(service)).toBe(status)
  expect(service.listeners.size).toBe(1)
})

test('an old answer that comes late does not replace a new one', async () => {
  const service = new FakeChatAgentsService(new FakeChatService())
  const old = await service.status()
  let answerFirst = (_: ChatAgentsStatus) => {}
  const answers = [new Promise<ChatAgentsStatus>((resolve) => (answerFirst = resolve))]
  service.status = () => answers.shift() ?? Promise.resolve({ ...old, isPaused: true })
  const status = useChatAgentsStore().statusOf(service)
  service.change({})
  await flushPromises()
  answerFirst(old)
  await flushPromises()
  expect(status.value?.isPaused).toBe(true)
})
