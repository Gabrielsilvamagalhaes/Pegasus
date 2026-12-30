import { expect, test } from 'vitest'
import { nextTick, ref } from 'vue'
import { useDictatedDraft } from '../useDictatedDraft'

test('puts what was said behind what was typed', () => {
  const draft = ref('Check this: ')
  const { checks, add } = useDictatedDraft(draft, ref(null))
  expect(checks.value).toEqual([])
  add('port 8080')
  expect(draft.value).toBe('Check this: port 8080')
  add('on prod-01')
  expect(draft.value).toBe('Check this: port 8080 on prod-01')
  expect(checks.value).toEqual(['8080', 'prod-01'])
})

test('follows corrections, and ends with the message', async () => {
  const draft = ref('')
  const { checks, add } = useDictatedDraft(draft, ref(null))
  add('port 5422')
  draft.value = 'port 5432'
  expect(checks.value).toEqual(['5432'])
  draft.value = ''
  await nextTick()
  draft.value = 'typed 1'
  expect(checks.value).toEqual([])
})

test('selects a word in the field', () => {
  const field = document.createElement('textarea')
  field.value = 'port 5422'
  document.body.append(field)
  const { select } = useDictatedDraft(ref('port 5422'), ref(field))
  select('5422')
  expect([field.selectionStart, field.selectionEnd]).toEqual([5, 9])
  expect(document.activeElement).toBe(field)
  select('gone')
  expect(field.selectionStart).toBe(5)
})
