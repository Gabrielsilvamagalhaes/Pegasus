import { flushPromises } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { effectScope } from 'vue'
import {
  chatItem,
  chatSnapshot,
  FakeChatService,
} from '../../../services/chat/__tests__/FakeChatService'
import { useConversation } from '../useConversation'

function follow(service: FakeChatService) {
  const conversation = effectScope().run(() => useConversation(service))
  if (!conversation) throw new Error('no conversation')
  return conversation
}

const message = { text: 'Is it full?', hostId: 'h1', directory: '/srv', sessionId: '' }

describe('useConversation', () => {
  it('shows what the user sent and what the agent answers', async () => {
    const service = new FakeChatService()
    const { chat, send } = follow(service)
    await flushPromises()
    expect(await send(message)).toBe(true)
    service.change({}, [chatItem({ position: 1, state: 'running', text: 'No' })])
    service.change({ growth: { position: 1, text: ', half.' } })
    service.change({ turn: 'idle' })
    expect(service.sent).toEqual([message])
    expect(chat.value?.items.map((item) => item.text)).toEqual(['Is it full?', 'No, half.'])
    expect(chat.value?.turn).toBe('idle')
  })

  it('keeps the changes that come before the chat itself', async () => {
    const service = new FakeChatService(chatSnapshot({ revision: 4 }))
    const before = service.chat
    service.current = async () => before
    const { chat } = follow(service)
    service.change({}, [chatItem({ text: 'early' })])
    await flushPromises()
    expect(chat.value).toMatchObject({ revision: 5, items: [{ text: 'early' }] })
  })

  it('reads the chat again when a change was lost', async () => {
    const service = new FakeChatService()
    const { chat } = follow(service)
    await flushPromises()
    const [listener] = service.listeners
    service.listeners.clear()
    service.change({}, [chatItem({ text: 'lost' })])
    if (listener) service.listeners.add(listener)
    service.change({}, [chatItem({ position: 1, text: 'heard' })])
    await flushPromises()
    expect(chat.value?.items.map((item) => item.text)).toEqual(['lost', 'heard'])
  })

  it('says why a message was not sent, until the next try', async () => {
    const service = new FakeChatService()
    const { failure, send, isBusy } = follow(service)
    service.error = new Error('boom', { cause: { code: 'chat.blocked', detail: '' } })
    expect(await send(message)).toBe(false)
    expect(failure.value?.code).toBe('chat.blocked')
    expect(isBusy.value).toBe(false)
    service.error = null
    expect(await send(message)).toBe(true)
    expect(failure.value).toBeNull()
  })

  it('goes to another chat, a new one, and deletes one', async () => {
    const service = new FakeChatService(chatSnapshot({ items: [chatItem()] }))
    const { chat, open, startNew, remove, stop } = follow(service)
    await flushPromises()
    await open('old')
    expect(chat.value).toMatchObject({ id: 'old', items: [] })
    await startNew()
    expect(chat.value?.id).toBe('old+')
    expect(await remove('old')).toBe(true)
    await stop()
    expect(service.calls).toEqual(['open old', 'startNew', 'remove old', 'stop'])
  })
})
