import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { auditEntry, FakeAuditService } from '../../../services/audit/__tests__/FakeAuditService'
import { auditServiceKey } from '../../../services/audit/auditService'
import AuditSection from '../AuditSection.vue'

test('opens and closes the log without moving the focus into it', async () => {
  const wrapper = mount(AuditSection, {
    attachTo: document.body,
    global: {
      plugins: [createPinia(), createTranslations()],
      provide: { [auditServiceKey as symbol]: new FakeAuditService([auditEntry()]) },
    },
  })
  const field = document.body.appendChild(document.createElement('input'))
  field.focus()
  await wrapper.get('[name=toggle-audit]').trigger('click')
  await flushPromises()
  expect(wrapper.findAll('li')).toHaveLength(1)
  expect(document.activeElement).toBe(field)
  await wrapper.get('[name=toggle-audit]').trigger('click')
  expect(wrapper.find('li').exists()).toBe(false)
  wrapper.unmount()
  field.remove()
})

test('shows nothing without the service', () => {
  const wrapper = mount(AuditSection, {
    global: { plugins: [createPinia(), createTranslations()] },
  })
  expect(wrapper.find('button').exists()).toBe(false)
})
