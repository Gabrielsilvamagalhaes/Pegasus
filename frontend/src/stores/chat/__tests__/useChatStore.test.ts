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

it('puts a text back before what is typed for that agent', () => {
  const store = useChatStore()
  store.putBackDraft(1, 'first')
  expect(store.draft).toBe('first')
  store.putBackDraft(1, 'earlier')
  store.putBackDraft(1, '')
  store.putBackDraft(2, 'of another')
  expect(store.draft).toBe('earlier\nfirst')
})
