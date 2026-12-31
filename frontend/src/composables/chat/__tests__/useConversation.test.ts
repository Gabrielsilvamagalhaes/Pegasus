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

const engine = { model: '', effort: '' }
const message = {
  text: 'Is it full?',
  attachments: [],
  hostId: 'h1',
  directory: '/srv',
  sessionId: '',
  ...engine,
}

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

  it('leaves out what another agent writes', async () => {
    const service = new FakeChatService()
    const { chat } = follow(service)
    await flushPromises()
    for (const listener of service.listeners) {
      listener({ ...service.chat, agent: 2, revision: 9, growth: null, items: [chatItem()] })
    }
    await flushPromises()
    expect(chat.value).toMatchObject({ agent: 1, revision: 1, items: [] })
  })

  it('goes to the chat of another agent, whose revisions are lower', async () => {
    const service = new FakeChatService(chatSnapshot({ revision: 8 }))
    const { chat, goTo } = follow(service)
    await flushPromises()
    const other = chatSnapshot({ agent: 2, revision: 1 })
    service.chat = { ...other, revision: 2, title: 'What came while it was on its way' }
    expect(await goTo(async () => other)).toBe(true)
    await flushPromises()
    expect(chat.value).toMatchObject({ agent: 2, revision: 2 })
  })

  it('stays with the last agent the user went to, whichever answers first', async () => {
    const service = new FakeChatService()
    const { chat, goTo } = follow(service)
    await flushPromises()
    let answer = () => {}
    const slow = new Promise<void>((resolve) => (answer = resolve))
    const first = goTo(async () => {
      await slow
      return chatSnapshot({ agent: 2 })
    })
    service.chat = chatSnapshot({ agent: 3 })
    await goTo(async () => service.chat)
    answer()
    await first
    expect(chat.value?.agent).toBe(3)
  })

  it('asks again when the user went elsewhere while the chat was on its way', async () => {
    const service = new FakeChatService()
    const old = service.chat
    let answer = () => {}
    const slow = new Promise<void>((resolve) => (answer = resolve))
    service.current = async () => {
      service.current = async () => service.chat
      await slow
      return old
    }
    const { chat, goTo } = follow(service)
    service.chat = chatSnapshot({ agent: 2 })
    await goTo(async () => service.chat)
    answer()
    await flushPromises()
    expect(chat.value?.agent).toBe(2)
  })
})
