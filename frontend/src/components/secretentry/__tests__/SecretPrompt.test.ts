import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import { shellRegionEntries } from '../../../views/shellRegions'
import CredentialLayer from '../../credentials/CredentialLayer.vue'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'
import SecretPrompt from '../SecretPrompt.vue'
import { countGuards, countPasswordFields } from './passwordFields'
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

/**
 * Every file of the frontend with a password field, and how many it has. A new one
 * belongs in `SecretPrompt` or `SavedSecretField`, or has a guard of its own and a
 * line here.
 */
const passwordFields = {
  '../../database/DatabaseLoginFields.vue': 1,
  '../../database/DatabasePasswordForm.vue': 1,
  '../../files/SudoQuestionCard.vue': 1,
  '../../keyauth/KeyInstallPassword.vue': 1,
  '../../keyauth/NewPassphraseInput.vue': 1,
  '../../reconnect/LostPasswordForm.vue': 1,
  '../../systemd/ServicePassword.vue': 1,
  '../../terminal/TypedServerLogin.vue': 1,
  '../SavedSecretField.vue': 1,
  '../SecretPrompt.vue': 1,
}
/** The quick connection form closes only for a tab the user waits for untouched. */
const unguarded = ['../../terminal/TypedServerLogin.vue']

test('every password field of the frontend is known, and has a guard of its own', () => {
  const sources = import.meta.glob<string>(
    ['../../../**/*.{vue,ts,tsx,js,jsx,mts}', '!**/__tests__/**'],
    { query: '?raw', import: 'default', eager: true },
  )
  expect(Object.keys(sources)).toContain('../../../views/WindowShell.vue')
  const found = Object.entries(sources)
    .map(([path, source]) => ({ path, source, fields: countPasswordFields(source) }))
    .filter(({ fields }) => fields > 0)
  expect(Object.fromEntries(found.map(({ path, fields }) => [path, fields]))).toEqual(
    passwordFields,
  )
  const bare = found.filter(({ source, fields }) => countGuards(source) < fields)
  expect(bare.map(({ path }) => path)).toEqual(unguarded)
})

test.each([
  ['<input name="a" type="password" />', 1],
  ["<input\n  type='password'>", 1],
  [`<input @input="() => a > b" :type="shown ? 'text' : 'password'" />`, 1],
  ['<input v-bind:type="fieldType">', 1],
  ['<input v-bind="attributes" />', 1],
  ['<input type="text" v-bind="attributes" />', 1],
  ['<input :[name]="value" />', 1],
  ['<input v-bind:[name]="value" />', 1],
  ['<component :is="field" type="password" />', 1],
  ['<component :is="field" :type="kind" />', 1],
  ['<input type="password"><input type="password">', 2],
  ['const Field = () => <input type={kind} />', 1],
  ['const Field = () => <input {...props} />', 1],
  ["const Field = () => <input type={'password'} />", 1],
  ["h('input', { type: 'password' })", 1],
  ["h('input', { type: props.type })", 1],
  ["const kind = 'password'\nh('input', { type: kind })", 1],
  ["h('input', { name: 'a', type })", 1],
  ["h('input', { ...attrs })", 1],
  ["h('input', { ['type']: kind })", 1],
  ["h('input', attrs)", 1],
  ["h('input', mergeProps(attrs, { name: 'a' }))", 1],
  ["h(tag, { type: 'password' })", 1],
  ["createVNode('input', { 'type': kind })", 1],
  ["field.setAttribute('type', 'password')", 1],
  ["field.setAttribute('type', kind)", 1],
  ['field.setAttribute(name, kind)', 1],
  ["field.type = 'password'", 1],
  ['field.type = kind', 1],
  ["field['type'] = kind", 1],
  ['<input type="checkbox" name="password" />', 0],
  ['<input type="checkbox" :name="kind" />', 0],
  ['<input v-model="name" name="a" />', 0],
  ['<button :type="kind" />', 0],
  ["h('input', { name: 'again' })", 0],
  ["h('input')", 0],
  ["h('button', { type: kind })", 0],
  ['h(HostList, { type: kind })', 0],
  ["document.createElement('input')", 0],
  ["field.type = 'text'", 0],
  ["if (event.type === 'password') stop()", 0],
])('%s holds %d password fields', (source, expected) => {
  expect(countPasswordFields(source)).toBe(expected)
})

test.each([
  ["import { useFormSecret } from './useFormSecret'", 0],
  ['export function useFormSecret(section) {}', 0],
  ['/** @example useFormSecret(section, entry) */', 0],
  ['// useFormSecret(section, entry)', 0],
  ['useFormSecret(first, entry)\nuseFormSecret(second, entry)', 2],
  ['const { answer } = useSecretPrompt(elements, entry, calls)', 1],
])('%s has %d guards', (source, expected) => {
  expect(countGuards(source)).toBe(expected)
})
