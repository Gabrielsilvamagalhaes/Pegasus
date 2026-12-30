import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { effectScope, nextTick, ref } from 'vue'
import { useDictatedDraft } from '../useDictatedDraft'

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

function draftOf(text: string, field: HTMLTextAreaElement | null = null) {
  const draft = ref(text)
  const dictated = effectScope().run(() => useDictatedDraft(draft, ref(field)))
  if (!dictated) throw new Error('no scope')
  return { draft, ...dictated }
}

test('puts what was said behind what was typed', () => {
  const { draft, checks, insert } = draftOf('Check this: ')
  expect(checks.value).toEqual([])
  insert('port 8080')
  expect(draft.value).toBe('Check this: port 8080')
  insert('on prod-01')
  expect(draft.value).toBe('Check this: port 8080 on prod-01')
  expect(checks.value).toEqual(['8080', 'prod-01'])
})

test('follows corrections, and ends with the message', async () => {
  const { draft, checks, insert } = draftOf('')
  insert('port 5422')
  draft.value = 'port 5432'
  expect(checks.value).toEqual(['5432'])
  draft.value = ''
  await nextTick()
  draft.value = 'typed 1'
  expect(checks.value).toEqual([])
})

test('corrects what was said in its place, and shows for a moment what changed', () => {
  const { draft, corrected, insert, correct } = draftOf('Now:')
  insert('git pool')
  draft.value += ', please'
  correct('git pull')
  expect(draft.value).toBe('Now: git pull, please')
  expect(corrected.value.filter((part) => part.isChanged).map((part) => part.text)).toEqual([
    'pull',
  ])
  vi.advanceTimersByTime(1000)
  expect(corrected.value).toEqual([])
})

test('shows no correction behind another text', () => {
  const { draft, corrected, insert, correct } = draftOf('')
  insert('git pool')
  correct('git pull')
  expect(corrected.value).not.toEqual([])
  draft.value = 'git pull!'
  expect(corrected.value).toEqual([])
})

test('leaves alone what the user changed or sent', () => {
  const { draft, insert, correct } = draftOf('')
  insert('git pool')
  draft.value = 'git push'
  correct('git pull')
  expect(draft.value).toBe('git push')
  draft.value = ''
  correct('git pull')
  expect(draft.value).toBe('')
})

test('takes a text that only came at the end', () => {
  const { draft, insert, correct } = draftOf('Now:')
  insert('')
  expect(draft.value).toBe('Now:')
  draft.value = 'Now: and'
  correct('git pull')
  expect(draft.value).toBe('Now: and git pull')
})

test('keeps the cursor where the user goes on', async () => {
  const field = document.createElement('textarea')
  const { draft, insert, correct } = draftOf('', field)
  insert('git pool')
  draft.value = 'git pool now'
  field.value = draft.value
  field.setSelectionRange(9, 9)
  correct('git pull it')
  field.value = draft.value
  await nextTick()
  expect([field.value, field.selectionStart]).toEqual(['git pull it now', 12])
})

test('selects a word in the field', () => {
  const field = document.createElement('textarea')
  field.value = 'port 5422'
  document.body.append(field)
  const { select } = draftOf('port 5422', field)
  select('5422')
  expect([field.selectionStart, field.selectionEnd]).toEqual([5, 9])
  expect(document.activeElement).toBe(field)
  select('gone')
  expect(field.selectionStart).toBe(5)
})
