import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { auditEntry } from '../../../services/audit/__tests__/FakeAuditService'
import AuditEntryRow from '../AuditEntryRow.vue'

function show(text: string, escaped: boolean) {
  return mount(AuditEntryRow, {
    props: { entry: auditEntry({ session: [{ text, escaped }] }) },
    global: { plugins: [createTranslations()] },
  })
}

test('shows a session ID as it shows a command, with what hides in it marked', () => {
  expect(show('\\u202e', true).get('[data-field=session] mark').text()).toBe('\\u202e')
})

test('says when the agent sent no session of its own', () => {
  expect(show('invalid', false).get('[data-field=session]').text()).toBe(
    'Not a session of this client',
  )
})

test.each([
  ['allowed_by_policy', 'completed', 'Needs no approval', 'Typed'],
  ['denied', 'not_run', 'Denied', 'Not typed'],
  ['approved', 'unknown', 'Approved', 'May have been typed'],
  ['approved', 'first_key_typed', 'Approved', 'Only the first key typed'],
] as const)('tells an input that was %s from a command', (decision, outcome, who, what) => {
  const wrapper = mount(AuditEntryRow, {
    props: { entry: auditEntry({ isInput: true, decision, outcome, exitCode: null }) },
    global: { plugins: [createTranslations()] },
  })
  expect(wrapper.get('[data-field=input]').text()).toContain('not a command')
  expect(wrapper.get('[data-field=decision]').text()).toBe(who)
  expect(wrapper.get('[data-field=outcome]').text()).toBe(what)
})

test('says of a command that it ran', () => {
  const wrapper = show('session-a', false)
  expect(wrapper.find('[data-field=input]').exists()).toBe(false)
  expect(wrapper.get('[data-field=outcome]').text()).toBe('Completed')
})
