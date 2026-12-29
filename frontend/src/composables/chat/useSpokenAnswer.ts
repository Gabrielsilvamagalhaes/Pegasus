import { type Ref, ref, watch } from 'vue'
import type { ChatSnapshot } from '../../types/chat/chat'

function finishedAnswers(chat: ChatSnapshot | null): string[] {
  const answers = chat?.items.filter(({ kind, state }) => kind === 'agent' && state === 'done')
  return answers?.map(({ text }) => text) ?? []
}

/**
 * What a screen reader says about the chat: each text of the agent once it is whole,
 * never the pieces it is written in, nor what an earlier chat already holds.
 *
 * @example const spoken = useSpokenAnswer(chat)
 */
export function useSpokenAnswer(chat: Readonly<Ref<ChatSnapshot | null>>): Readonly<Ref<string>> {
  const spoken = ref('')
  watch(chat, (now, before) => {
    if (!before || now?.id !== before.id) {
      spoken.value = ''
      return
    }
    const answers = finishedAnswers(now)
    if (answers.length > finishedAnswers(before).length) spoken.value = answers.at(-1) ?? ''
  })
  return spoken
}
