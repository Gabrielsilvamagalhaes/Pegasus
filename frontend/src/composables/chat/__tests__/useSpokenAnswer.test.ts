import { expect, it } from 'vitest'
import { effectScope, nextTick, shallowRef } from 'vue'
import { chatItem, chatSnapshot } from '../../../services/chat/__tests__/FakeChatService'
import type { ChatSnapshot } from '../../../types/chat/chat'
import { useSpokenAnswer } from '../useSpokenAnswer'

it('says whole answers as they come, and nothing of an earlier chat', async () => {
  const chat = shallowRef<ChatSnapshot | null>(null)
  const scope = effectScope()
  const spoken = scope.run(() => useSpokenAnswer(chat))
  const show = async (next: Partial<ChatSnapshot>) => {
    chat.value = chatSnapshot(next)
    await nextTick()
    return spoken?.value
  }
  const old = chatItem({ text: 'Old answer.' })
  const growing = chatItem({ position: 1, state: 'running', text: 'The di' })
  expect(await show({ items: [old] })).toBe('')
  expect(await show({ items: [old, growing] })).toBe('')
  expect(await show({ items: [old, { ...growing, state: 'done', text: 'The disk.' }] })).toBe(
    'The disk.',
  )
  expect(await show({ id: 'other', items: [old, old, old] })).toBe('')
  scope.stop()
})
