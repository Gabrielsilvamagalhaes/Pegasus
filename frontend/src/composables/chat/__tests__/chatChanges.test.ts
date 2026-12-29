import { describe, expect, it } from 'vitest'
import { chatItem, chatSnapshot } from '../../../services/chat/__tests__/FakeChatService'
import type { ChatChange } from '../../../types/chat/chat'
import { createChatChangeQueue, withChange } from '../chatChanges'

function change(revision: number, over: Partial<ChatChange> = {}): ChatChange {
  return { ...chatSnapshot({ revision, turn: 'working' }), growth: null, ...over }
}

describe('withChange', () => {
  it('replaces and adds lines and keeps the others as they are', () => {
    const kept = chatItem({ kind: 'user', text: 'Is it full?' })
    const chat = chatSnapshot({ items: [kept, chatItem({ position: 1, text: 'I' })] })
    const items = [
      chatItem({ position: 1, text: 'I look.' }),
      chatItem({ position: 2, text: 'Yes.' }),
    ]
    const next = withChange(chat, change(2, { items, title: 'Disk' }))
    expect(next.items.map((item) => item.text)).toEqual(['Is it full?', 'I look.', 'Yes.'])
    expect(next.items[0]).toBe(kept)
    expect(next).toMatchObject({ revision: 2, turn: 'working', title: 'Disk' })
  })

  it('adds a piece of text to the line that grows', () => {
    const chat = chatSnapshot({ items: [chatItem({ text: 'The disk' })] })
    const next = withChange(chat, change(2, { growth: { position: 0, text: ' is full' } }))
    expect(next.items[0]?.text).toBe('The disk is full')
  })
})

describe('createChatChangeQueue', () => {
  it('waits for the change between, and drops what the chat already has', () => {
    const queue = createChatChangeQueue()
    queue.add(change(1, { title: 'old' }))
    queue.add(change(3, { title: 'third' }))
    const early = queue.applyTo(chatSnapshot({ revision: 1 }))
    expect(early).toMatchObject({ isMissing: true, chat: { revision: 1, title: '' } })
    queue.add(change(2, { title: 'second' }))
    expect(queue.applyTo(early.chat)).toMatchObject({
      isMissing: false,
      chat: { revision: 3, title: 'third' },
    })
  })
})
