import { type ComputedRef, computed, nextTick, type Ref, ref, watch } from 'vue'
import { wordsToCheck } from './wordsToCheck'

/** The text of a field that was partly spoken. */
export interface DictatedDraft {
  /** The words to look at before the text is sent. Empty when nothing was dictated. */
  checks: ComputedRef<string[]>
  /** Puts what was said behind what is there. */
  add(text: string): void
  /** Selects a word in the field, to type another one over it. */
  select(word: string): void
}

/**
 * Joins what was said to a draft, which is never sent by itself.
 *
 * @example const { checks, add } = useDictatedDraft(draft, useTemplateRef('field'))
 */
export function useDictatedDraft(
  draft: Ref<string>,
  field: Readonly<Ref<HTMLTextAreaElement | null>>,
): DictatedDraft {
  const isDictated = ref(false)
  // Sent or deleted: what comes next is typed until it is dictated again.
  watch(
    draft,
    (text) => {
      if (!text.trim()) isDictated.value = false
    },
    { flush: 'sync' },
  )
  return {
    checks: computed(() => (isDictated.value ? wordsToCheck(draft.value) : [])),
    add: (text) => {
      draft.value = [draft.value.trimEnd(), text].filter(Boolean).join(' ')
      isDictated.value = true
      // The user goes on behind it. The field has the text only after the next update.
      void nextTick(() => field.value?.setSelectionRange(draft.value.length, draft.value.length))
    },
    select: (word) => {
      const start = draft.value.indexOf(word)
      if (start < 0) return
      field.value?.focus()
      field.value?.setSelectionRange(start, start + word.length)
    },
  }
}
