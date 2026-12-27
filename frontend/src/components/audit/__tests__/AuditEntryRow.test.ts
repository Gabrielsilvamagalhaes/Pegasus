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
