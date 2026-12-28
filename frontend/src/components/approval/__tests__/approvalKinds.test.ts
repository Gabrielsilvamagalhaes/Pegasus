import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { approvalKindViews } from '../approvalKinds'

test('every kind has a title and something to show', () => {
  const { te } = createTranslations().global
  for (const [kind, view] of Object.entries(approvalKindViews)) {
    expect(view && te(view.title), kind).toBe(true)
    expect(view?.body, kind).toBeTruthy()
  }
  expect(Object.keys(approvalKindViews)).toContain('command')
  expect(Object.keys(approvalKindViews)).toContain('transfer')
  expect(Object.keys(approvalKindViews)).toContain('input')
})
