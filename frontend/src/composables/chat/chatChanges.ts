import type { ChatChange, ChatItem, ChatSnapshot } from '../../types/chat/chat'

function withGrowth(items: readonly ChatItem[], growth: ChatChange['growth']): readonly ChatItem[] {
  if (!growth) return items
  return items.map((item) =>
    item.position === growth.position ? { ...item, text: item.text + growth.text } : item,
  )
}

/**
 * Adds a change to the chat it follows on. Lines that did not change stay the same
 * objects, so that only the others are drawn again.
 *
 * @example chat.value = withChange(chat.value, change)
 */
export function withChange(chat: ChatSnapshot, change: ChatChange): ChatSnapshot {
  const { growth, items: changed, ...rest } = change
  const items = [...chat.items]
  for (const item of changed) items[item.position] = item
  return { ...rest, items: withGrowth(items, growth) }
}

/** The changes that arrived before the ones they follow on. */
export interface ChatChangeQueue {
  add(change: ChatChange): void
  /** Applies what fits, in order. `isMissing` says that a change between was lost. */
  applyTo(chat: ChatSnapshot): { chat: ChatSnapshot; isMissing: boolean }
}

/**
 * Puts the changes in the order of their revisions: each came from the backend on its
 * own, and some while the chat itself was on its way. Those of other agents are left out.
 *
 * @example const queue = createChatChangeQueue(); queue.add(change); queue.applyTo(chat)
 */
export function createChatChangeQueue(): ChatChangeQueue {
  let waiting: ChatChange[] = []
  return {
    add: (change) => {
      waiting = [...waiting, change].sort((a, b) => a.revision - b.revision)
    },
    applyTo: (start) => {
      let chat = start
      waiting = waiting.filter((change) => {
        // Of an agent that is not in front. Its chat is read again once it is.
        if (change.agent !== start.agent) return false
        if (change.revision > chat.revision + 1) return true
        if (change.revision > chat.revision) chat = withChange(chat, change)
        return false
      })
      return { chat, isMissing: waiting.length > 0 }
    },
  }
}
