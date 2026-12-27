import { expect, test } from 'vitest'
import { createTranslations, mergeFeatureMessages } from '../createTranslations'

test('namespaces each file by its feature', () => {
  const merged = mergeFeatureMessages({
    './en/hosts.json': { add: 'Add host' },
    './en/audit.json': { title: 'Audit log' },
  })
  expect(merged).toEqual({ hosts: { add: 'Add host' }, audit: { title: 'Audit log' } })
})

test('rejects a path that names no feature', () => {
  expect(() => mergeFeatureMessages({ './en/hosts.yaml': {} })).toThrow(
    'invalid locale file: ./en/hosts.yaml; expected ./en/<feature>.json',
  )
})

test('loads the English files', () => {
  const messages = createTranslations().global.messages as unknown as {
    value: { en: { terminal: { form: { submit: string } } } }
  }
  expect(messages.value.en.terminal.form.submit).toBe('Connect')
})
