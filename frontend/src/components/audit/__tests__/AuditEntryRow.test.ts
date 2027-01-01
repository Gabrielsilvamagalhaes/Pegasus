import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { auditEntry } from '../../../services/audit/__tests__/FakeAuditService'
import AuditEntryRow from '../AuditEntryRow.vue'

/** An entry with this session, with its details open. */
async function show(text: string, escaped: boolean) {
  const wrapper = mount(AuditEntryRow, {
    props: { entry: auditEntry({ session: [{ text, escaped }] }) },
    global: { plugins: [createTranslations()] },
  })
  await wrapper.get('[name=toggle-entry]').trigger('click')
  return wrapper
}

test('shows a session ID as it shows a command, with what hides in it marked', async () => {
  expect((await show('\\u202e', true)).get('[data-field=session] mark').text()).toBe('\\u202e')
})

test('says when the agent sent no session of its own', async () => {
  expect((await show('invalid', false)).get('[data-field=session]').text()).toBe(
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

test('says of a command that it ran', async () => {
  const wrapper = await show('session-a', false)
  expect(wrapper.find('[data-field=input]').exists()).toBe(false)
  expect(wrapper.get('[data-field=outcome]').text()).toBe('Completed')
})

test('the command is whole only when its row is open', async () => {
  const wrapper = await show('session-a', false)
  expect(wrapper.get('pre').text()).toBe('ls')
  await wrapper.get('[name=toggle-entry]').trigger('click')
  expect(wrapper.find('pre').exists()).toBe(false)
  expect(wrapper.get('[name=toggle-entry]').attributes('aria-expanded')).toBe('false')
})

test('an exit code tells a failure by its color', () => {
  const wrapper = mount(AuditEntryRow, {
    props: { entry: auditEntry({ exitCode: 3 }) },
    global: { plugins: [createTranslations()] },
  })
  expect(wrapper.get('[data-field=exit-code]').classes()).toContain('failed')
})

test.each([
  ['db-primary', 'db-primary'],
  ['', 'storefront'],
])('names the database of a query on the host "%s"', (hostName, shown) => {
  const entry = auditEntry({ isQuery: true, databaseName: 'storefront', hostName, exitCode: null })
  const wrapper = mount(AuditEntryRow, {
    props: { entry },
    global: { plugins: [createTranslations()] },
  })
  expect(wrapper.get('.host').text()).toBe(shown)
  expect(wrapper.get('[data-field=query]').text()).toBe('Query on storefront')
  expect(wrapper.get('[data-field=decision]').text()).toBe('Approved')
})

test('says so when the database of a query is not known', () => {
  const entry = auditEntry({ isQuery: true, hostName: '' })
  const wrapper = mount(AuditEntryRow, {
    props: { entry },
    global: { plugins: [createTranslations()] },
  })
  expect(wrapper.get('[data-field=query]').text()).toBe('Query on an unknown database')
})
