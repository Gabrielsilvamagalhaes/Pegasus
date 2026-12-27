import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import { shellRegionEntries } from '../../../views/shellRegions'
import CredentialLayer from '../../credentials/CredentialLayer.vue'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'
import SecretPrompt from '../SecretPrompt.vue'
import { hasPasswordField } from './passwordFields'
import { mountOpenTab, pointAt, typeKeys, useControlledTime } from './windowKeyboard'

beforeEach(useControlledTime)
afterEach(() => vi.useRealTimers())

/** What another feature writes to ask for a secret: the dialog, and no more. */
async function mountFeaturePrompt() {
  const asking = ref(false)
  const sent: string[] = []
  const answer = async (secret: string) => {
    sent.push(secret)
    asking.value = false
    return true
  }
  const texts = { label: 'sudo', submitText: 'Send', cancelText: 'Cancel', answering: false }
  const entry = { id: 'sudo-1', name: 'web-1' }
  const sudoPrompt = () => h(SecretPrompt, { entry, ...texts, answer, dismiss: async () => true })
  const layers = defineComponent(() => () => [
    h(HostWorkspaceLayer),
    asking.value ? sudoPrompt() : null,
  ])
  const mounted = await mountOpenTab(layers)
  asking.value = true
  await flushPromises()
  return { ...mounted, asking, sent }
}

test('the dialog of any feature keeps the keys from the terminal by itself', async () => {
  const mounted = await mountFeaturePrompt()
  const { terminal, asking, sent, wrapper } = mounted
  expect(wrapper.get('.workspace').attributes('inert')).toBeDefined()
  await typeKeys('s3c')
  asking.value = false
  await flushPromises()
  await typeKeys('ret\n')
  expect(terminal.typed).toEqual([])
  expect(sent).toEqual([])
  expect(wrapper.get('.interrupted').text()).toContain('web-1')
})

test('the dialog of any feature answers once, and then the terminal has its keys', async () => {
  const mounted = await mountFeaturePrompt()
  await pointAt(mounted, '[name=credential]')
  await typeKeys('\ns3cret\nls')
  expect(mounted.sent).toEqual(['s3cret'])
  expect(mounted.terminal.typed.join('')).toBe('ls')
})

test('the window has the layer that mounts the guard', () => {
  expect(shellRegionEntries.map((entry) => entry.content)).toContain(CredentialLayer)
})

/** The quick connection form closes only for a tab the user waits for untouched. */
const unguarded = ['../../terminal/ConnectForm.vue']

test('every password field of the frontend is in SecretPrompt or uses useFormSecret', () => {
  const sources = import.meta.glob<string>(['../../../**/*.{vue,ts}', '!**/__tests__/**'], {
    query: '?raw',
    import: 'default',
    eager: true,
  })
  expect(Object.keys(sources)).toContain('../../../views/WindowShell.vue')
  const bare = Object.entries(sources)
    .filter(([, source]) => hasPasswordField(source))
    .filter(([, source]) => !/useSecretPrompt\(|useFormSecret\(/.test(source))
    .map(([path]) => path)
  expect(bare).toEqual(unguarded)
})

test.each([
  ['<input name="a" type="password" />', true],
  ["<input\n  type='password'>", true],
  [`<input @input="() => a > b" :type="shown ? 'text' : 'password'" />`, true],
  ['<input v-bind:type="fieldType">', true],
  ['<input v-bind="attributes" />', true],
  ["h('input', { type: 'password' })", true],
  ["field.setAttribute('type', 'password')", true],
  ['<input type="checkbox" name="password" />', false],
  ['<button :type="kind" />', false],
])('%s holds a password: %s', (source, expected) => {
  expect(hasPasswordField(source)).toBe(expected)
})
