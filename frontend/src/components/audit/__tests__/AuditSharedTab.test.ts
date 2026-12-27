import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { auditEntry } from '../../../services/audit/__tests__/FakeAuditService'
import AuditEntryRow from '../AuditEntryRow.vue'

test.each([true, false])('says whether the tab was one the user shared (%s)', (shared) => {
  const row = mount(AuditEntryRow, {
    props: { entry: auditEntry({ shared }) },
    global: { plugins: [createTranslations()] },
  })
  expect(row.text().includes('In a tab of yours that you shared')).toBe(shared)
})
