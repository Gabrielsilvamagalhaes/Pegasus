import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent } from 'vue'
import { useFailureText } from '../../../composables/useFailureText'
import { createTranslations } from '../../../locales/createTranslations'

const params = {
  endpoint: 'web:22',
  known: 'SHA256:old',
  presented: 'SHA256:new',
  entry: '[web]:2222',
}

function explain(code: string): string {
  const explanation = defineComponent(() => {
    const textOf = useFailureText()
    return () => textOf({ code, detail: 'raw detail', params })
  })
  return mount(explanation, { global: { plugins: [createTranslations()] } }).text()
}

test.each([
  ['mismatch', ['web:22', 'SHA256:old', 'SHA256:new']],
  ['certificate', ['web:22', 'does not accept host certificates', 'no plain host key']],
  ['unreadable', ['web:22', 'cannot be read']],
  ['user_file_mismatch', ['web:22', 'SHA256:old', 'SHA256:new', 'ssh-keygen -R "[web]:2222"']],
  ['revoked', ['web:22', 'SHA256:new', 'revokes']],
])('explains hostkey.%s without the raw detail', (code, expected) => {
  const text = explain(`hostkey.${code}`)
  for (const part of expected) expect(text).toContain(part)
  expect(text).not.toContain('raw detail')
})
