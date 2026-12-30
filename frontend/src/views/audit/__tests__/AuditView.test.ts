import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { chooseOption } from '../../../components/dropdown/__tests__/dropdownInTests'
import { createTranslations } from '../../../locales/createTranslations'
import { auditEntry, FakeAuditService } from '../../../services/audit/__tests__/FakeAuditService'
import AuditView from '../AuditView.vue'

async function show(service: FakeAuditService) {
  const wrapper = mount(AuditView, {
    props: { service, shown: true },
    global: { plugins: [createTranslations()] },
  })
  await flushPromises()
  return wrapper
}

const hosts = [
  { id: 'web', name: 'web-1' },
  { id: 'db', name: 'db-1' },
]

test('lists the entries in the order given and filters by host', async () => {
  const entries = [auditEntry({ id: 2, hostId: 'db', hostName: 'db-1' }), auditEntry({ id: 1 })]
  const wrapper = await show(new FakeAuditService(entries, hosts))
  expect(wrapper.findAll('tbody tr').map((row) => row.attributes('data-entry'))).toEqual(['2', '1'])
  await chooseOption(wrapper, 'audit-host', 'web-1')
  expect(wrapper.findAll('tbody tr').map((row) => row.attributes('data-entry'))).toEqual(['1'])
})

test('tells a denied command from one that ended with exit code 0', async () => {
  const denied = auditEntry({ id: 2, decision: 'denied', outcome: 'not_run', exitCode: null })
  const wrapper = await show(new FakeAuditService([denied, auditEntry({ id: 1 })]))
  const [first, second] = wrapper.findAll('tbody tr')
  expect(first?.text()).toContain('Denied')
  expect(first?.find('[data-field=exit-code]').exists()).toBe(false)
  expect(second?.get('[data-field=exit-code]').text()).toBe('Exit code 0')
})

test('marks what would hide in a command and never draws it as markup', async () => {
  const parts = [
    { text: '<img src=x>', escaped: false },
    { text: '\\u202e', escaped: true },
  ]
  const wrapper = await show(new FakeAuditService([auditEntry({ parts })]))
  await wrapper.get('[name=toggle-entry]').trigger('click')
  expect(wrapper.get('pre').element.textContent).toBe('<img src=x>\\u202e')
  expect(wrapper.get('mark').text()).toBe('\\u202e')
  expect(wrapper.find('img').exists()).toBe(false)
})

test('offers older entries while there are any', async () => {
  const entries = [auditEntry({ id: 2 }), auditEntry({ id: 1 })]
  const wrapper = await show(new FakeAuditService(entries, [], 1))
  await wrapper.get('[name=older-audit]').trigger('click')
  await flushPromises()
  expect(wrapper.findAll('tbody tr')).toHaveLength(2)
  expect(wrapper.find('[name=older-audit]').exists()).toBe(false)
})

test('says that nothing was recorded, or why the log cannot be read', async () => {
  expect((await show(new FakeAuditService())).text()).toContain('No command')
  const broken = new FakeAuditService()
  broken.error = new Error('failed', { cause: { code: 'audit.storage', detail: 'disk' } })
  expect((await show(broken)).get('[role=alert]').text()).toContain('could not be read')
})

test('reads again when its tab comes back to the front', async () => {
  const service = new FakeAuditService([auditEntry({ id: 1 })])
  const wrapper = await show(service)
  await wrapper.setProps({ shown: false })
  service.entries = [auditEntry({ id: 2 }), ...service.entries]
  await wrapper.setProps({ shown: true })
  await flushPromises()
  expect(wrapper.findAll('tbody tr')).toHaveLength(2)
})
