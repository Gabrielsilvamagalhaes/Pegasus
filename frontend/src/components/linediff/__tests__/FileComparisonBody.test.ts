import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { fileComparison } from '../../../services/linediff/__tests__/fileComparison'
import type { FileComparison } from '../../../types/linediff/lineDiff'
import FileComparisonBody from '../FileComparisonBody.vue'

const show = (over: Partial<FileComparison> = {}) =>
  mount(FileComparisonBody, {
    props: { comparison: fileComparison(over) },
    global: { plugins: [createTranslations()] },
  })

test('shows the added and removed lines with their signs and numbers', () => {
  const wrapper = show()
  const cells = (kind: string) =>
    wrapper.findAll(`.line.${kind} span`).map((cell) => cell.element.textContent)
  expect(cells('removed')).toEqual(['40', '', '−'])
  expect(cells('added')).toEqual(['', '40', '+'])
  expect(wrapper.get('.line.added code').element.textContent).toBe('\tlisten 443;')
  expect(wrapper.text()).toContain('38 lines without a change')
})

test('says what a long difference leaves out', () => {
  const { diff } = fileComparison()
  const [hunk] = diff.hunks
  const line = { ...hunk?.lines[2], kind: 'added', old: 0, new: 1, text: 'a\u202E' } as const
  const lines = [{ ...line, cut: 12, noBreak: true }]
  const wrapper = show({ diff: { ...diff, omitted: 7, hunks: [{ skipped: 0, lines }] } })
  expect(wrapper.text()).toContain('7 more lines are not shown.')
  expect(wrapper.text()).toContain('12 more bytes')
  expect(wrapper.text()).toContain('no line end')
  expect(wrapper.get('mark').text()).toBe('\\u{202e}')
})

test.each([
  [{ outcome: 'not_text', beforeSize: 18432, afterSize: 24576 }, 'It was 18.0 KB and is now 24.0'],
  [{ outcome: 'not_text', beforeSize: -1, afterSize: 24576 }, 'It has 24.0 KB'],
  [{ outcome: 'not_kept', beforeSize: 24576, afterSize: -1 }, 'It had 24.0 KB'],
] as const)('explains %o', (over, text) => {
  const wrapper = show(over)
  expect(wrapper.text()).toContain(text)
  expect(wrapper.find('.line').exists()).toBe(false)
})
