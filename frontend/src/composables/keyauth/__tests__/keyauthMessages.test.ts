import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import messages from '../../../locales/en/keyauth.json'
import { useFailureText } from '../../useFailureText'

const path = '/home/a/my keys/id;rm -rf x $(whoami)'

/** The message of a `keyauth` code, as the form and the terminal show it. */
function shown(code: string): string {
  const failure = { code: `keyauth.${code}`, detail: 'boom', params: { path, value: path } }
  const message = defineComponent({
    setup: () => ({ text: useFailureText()(failure) }),
    template: '<p>{{ text }}</p>',
  })
  return mount(message, { global: { plugins: [createTranslations()] } }).text()
}

// A user may paste a command from a message into a shell, so no value of
// theirs may be part of one.
test.each(Object.keys(messages.errors))('%s puts no value inside a command', (code) => {
  const text = shown(code)
  expect(text).not.toMatch(/ssh-keygen[^,.]*(my keys|;|\$\()/)
  expect(text.split(path).length).toBeLessThanOrEqual(2)
})

test('the unsupported key message names the path once and a command without it', () => {
  const text = shown('unsupported')
  expect(text).toContain(`private key ${path}:`)
  expect(text).toContain('run ssh-keygen -p and give it that file')
})
