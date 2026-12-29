import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { effectScope } from 'vue'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import { useChatStore } from '../useChatStore'

beforeEach(() => setActivePinia(createPinia()))

it('keeps one conversation and the draft while the panel comes and goes', () => {
  const service = new FakeChatService()
  const panel = effectScope()
  const first = panel.run(() => useChatStore().conversationOf(service))
  useChatStore().draft = 'half a sent'
  panel.stop()
  expect(useChatStore().conversationOf(service)).toBe(first)
  expect(service.listeners.size).toBe(1)
  expect(useChatStore()).toMatchObject({ draft: 'half a sent', choice: 'front' })
})
