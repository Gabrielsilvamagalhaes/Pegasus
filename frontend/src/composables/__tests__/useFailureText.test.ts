import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent, h } from 'vue'
import { createTranslations } from '../../locales/createTranslations'
import type { CallFailure } from '../../services/callFailure'
import { useFailureText } from '../useFailureText'

function explain(failure: CallFailure): string {
  const Explanation = defineComponent(() => {
    const textOf = useFailureText()
    return () => h('p', textOf(failure))
  })
  return mount(Explanation, { global: { plugins: [createTranslations()] } }).text()
}

test('uses the message of the feature that owns the code', () => {
  const failure = { code: 'terminal.auth_rejected', detail: 'refused', params: {} }
  expect(explain(failure)).toBe('The server refused this user and password.')
})

test.each(['terminal.brand_new', 'nofeature', 'failure.unknown'])(
  'shows the detail of %s, which has no message of its own',
  (code) => {
    expect(explain({ code, detail: 'boom', params: {} })).toBe('Something went wrong: boom')
  },
)
