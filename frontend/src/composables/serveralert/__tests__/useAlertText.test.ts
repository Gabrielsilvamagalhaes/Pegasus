import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { serverAlert } from '../../../services/serveralert/__tests__/FakeServerAlertService'
import { type AlertText, useAlertText } from '../useAlertText'

function alertText(): AlertText {
  let text: AlertText | null = null
  const setup = () => {
    text = useAlertText()
    return () => null
  }
  mount({ setup }, { global: { plugins: [createTranslations()] } })
  if (!text) throw new Error('useAlertText returned nothing; expected the words')
  return text
}

test('several alerts of a server are counted', () => {
  const { line } = alertText()
  expect(line([])).toBe('')
  expect(line([serverAlert()])).toBe('/srv is 93% full')
  expect(line([serverAlert(), serverAlert()])).toBe('2 alerts')
})

test('an alert of another day tells the day', () => {
  const { more } = alertText()
  const old = new Date(2020, 4, 3, 14, 12).getTime()
  expect(more(serverAlert({ metric: 'memory', since: old }))).toMatch(/3.*12/)
  expect(more(serverAlert({ metric: 'memory' }))).not.toMatch(/,/)
})

test('a place cannot hide what it is', () => {
  const { short } = alertText()
  expect(short(serverAlert({ mountedOn: '/a\u202eb' }))).not.toContain('\u202e')
})
