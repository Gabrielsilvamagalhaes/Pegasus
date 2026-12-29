import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { auditEntry } from '../../../services/audit/__tests__/FakeAuditService'
import AuditEntryRow from '../AuditEntryRow.vue'

test.each([true, false])('says whether the tab was one the user shared (%s)', async (shared) => {
  const row = mount(AuditEntryRow, {
    props: { entry: auditEntry({ shared }) },
    global: { plugins: [createTranslations()] },
  })
  await row.get('[name=toggle-entry]').trigger('click')
  expect(row.text().includes('In a tab of yours that you shared')).toBe(shared)
})

test('says of an input in a shared tab that it is both', async () => {
  const row = mount(AuditEntryRow, {
    props: { entry: auditEntry({ shared: true, isInput: true }) },
    global: { plugins: [createTranslations()] },
  })
  await row.get('[name=toggle-entry]').trigger('click')
  expect(row.find('[data-field=input]').exists()).toBe(true)
  expect(row.find('[data-field=shared]').exists()).toBe(true)
})
