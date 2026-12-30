import {
  type ComputedRef,
  computed,
  nextTick,
  onScopeDispose,
  type Ref,
  ref,
  shallowRef,
  watch,
} from 'vue'
import { correctedText, type TextPart } from './correctedText'
import { wordsToCheck } from './wordsToCheck'

/** The text of a field that was partly spoken. */
export interface DictatedDraft {
  /** The words to look at before the text is sent. Empty when nothing was dictated. */
  checks: ComputedRef<string[]>
  /** The text with what `correct` just changed, for a moment. Otherwise empty. */
  corrected: ComputedRef<readonly TextPart[]>
  /** Puts what was said behind what is there. */
  insert(text: string): void
  /** Puts `text` in place of what was inserted last, unless the user changed that. */
  correct(text: string): void
  /** Selects a word in the field, to type another one over it. */
  select(word: string): void
}

/** As long as the animation in CorrectedWords.vue. */
const highlightTime = 900

/**
 * Joins what was said to a draft, which is never sent by itself. A better text may come
 * a little later, while the user already types.
 *
 * @example const { checks, insert } = useDictatedDraft(draft, useTemplateRef('field'))
 */
export function useDictatedDraft(
  draft: Ref<string>,
  field: Readonly<Ref<HTMLTextAreaElement | null>>,
): DictatedDraft {
  const isDictated = ref(false)
  const parts = shallowRef<readonly TextPart[]>([])
  let inserted = { start: 0, text: '' }
  let fading: ReturnType<typeof setTimeout> | undefined
  // Sent or deleted: what comes next is typed until it is dictated again.
  watch(
    draft,
    (text) => {
      if (!text.trim()) isDictated.value = false
    },
    { flush: 'sync' },
  )
  onScopeDispose(() => clearTimeout(fading))

  /** The field has a text only after the next update, and then its cursor is at the end. */
  function write(text: string, start: number, end: number): void {
    draft.value = text
    void nextTick(() => field.value?.setSelectionRange(start, end))
  }
  function insert(text: string): void {
    const typed = draft.value.trimEnd()
    const start = typed ? typed.length + 1 : 0
    const joined = typed && text ? `${typed} ${text}` : typed || text
    inserted = { start, text }
    if (!text) return
    isDictated.value = true
    write(joined, joined.length, joined.length)
  }
  function correct(text: string): void {
    if (!inserted.text) {
      insert(text)
      return
    }
    const { start, text: old } = inserted
    const end = start + old.length
    const whole = draft.value
    if (text === old || whole.slice(start, end) !== old) return
    inserted = { start, text }
    // The user may have gone on behind it, and stays where they are.
    const moved = (place = whole.length) =>
      place >= end ? place + text.length - old.length : place
    const { selectionStart, selectionEnd } = field.value ?? {}
    write(
      whole.slice(0, start) + text + whole.slice(end),
      moved(selectionStart),
      moved(selectionEnd),
    )
    highlight([
      { text: whole.slice(0, start), isChanged: false },
      ...correctedText(old, text),
      { text: whole.slice(end), isChanged: false },
    ])
  }
  function highlight(changed: readonly TextPart[]): void {
    parts.value = changed
    clearTimeout(fading)
    fading = setTimeout(() => {
      parts.value = []
    }, highlightTime)
  }
  return {
    checks: computed(() => (isDictated.value ? wordsToCheck(draft.value) : [])),
    // It stands behind the text of the field, so it has to be the same text.
    corrected: computed(() =>
      parts.value.map(({ text }) => text).join('') === draft.value ? parts.value : [],
    ),
    insert,
    correct,
    select: (word) => {
      const start = draft.value.indexOf(word)
      if (start < 0) return
      field.value?.focus()
      field.value?.setSelectionRange(start, start + word.length)
    },
  }
}
