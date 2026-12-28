import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  FakeUpdateService,
  updateState,
} from '../../../services/update/__tests__/FakeUpdateService'
import { updateServiceKey } from '../../../services/update/updateService'
import type { UpdateState } from '../../../types/update/update'
import UpdateDialog from '../UpdateDialog.vue'
import UpdateSection from '../UpdateSection.vue'

let unmount = () => {}
afterEach(() => unmount())

async function mountSection(changes: Partial<UpdateState> = {}) {
  const service = new FakeUpdateService(updateState(changes))
  const wrapper = mount(UpdateSection, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: { [updateServiceKey as symbol]: service },
    },
  })
  unmount = () => wrapper.unmount()
  await flushPromises()
  // The dialog is teleported to the body: a wrapper finds it only as a component.
  const dialog = () => wrapper.findComponent(UpdateDialog)
  const press = async (name: string) => {
    await (dialog().exists() ? dialog() : wrapper).get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  const change = async (changed: Partial<UpdateState>) => {
    service.become(changed)
    await flushPromises()
  }
  return { service, wrapper, dialog, press, change }
}

const offered: Partial<UpdateState> = { available: '0.2.0', sizeBytes: 10_600_000, checked: true }

test('shows nothing without the service', () => {
  const wrapper = mount(UpdateSection, { global: { plugins: [createTranslations()] } })
  expect(wrapper.text()).toBe('')
})

test.each<[Partial<UpdateState>, string]>([
  [{}, 'Pegasus 0.1.0'],
  [offered, 'Update to 0.2.0'],
  [{ ...offered, phase: 'downloading', receivedBytes: 5_300_000 }, 'Downloading 0.2.0: 50%'],
  [{ ...offered, phase: 'installing' }, 'Installing 0.2.0'],
  [{ ...offered, phase: 'installed' }, 'Restart to finish'],
])('the row for %o reads "%s"', async (changes, text) => {
  const { wrapper } = await mountSection(changes)
  expect(wrapper.get('[name=open-update]').text()).toBe(text)
})

test.each([
  ['', 'Pegasus, development build'],
  ['0.1.0', 'Pegasus 0.1.0, development build'],
])('a development build of "%s" offers nothing to press', async (current, text) => {
  const { wrapper } = await mountSection({ current, updatable: false })
  expect(wrapper.text()).toBe(text)
  expect(wrapper.find('button').exists()).toBe(false)
})

test('a new version neither opens the dialog nor takes the focus', async () => {
  const { dialog, change } = await mountSection()
  const field = document.body.appendChild(document.createElement('input'))
  field.focus()
  await change(offered)
  await change({ phase: 'installed' })
  expect(dialog().exists()).toBe(false)
  expect(document.activeElement).toBe(field)
  field.remove()
})

test('goes from the offer to the restart in one dialog', async () => {
  const { service, dialog, press, change } = await mountSection(offered)
  await press('open-update')
  expect(dialog().get<HTMLDialogElement>('dialog').element.open).toBe(true)
  expect(dialog().text()).toContain('downloads 10.6 MB from GitHub')
  await press('install-update')
  await change({ phase: 'downloading', receivedBytes: 5_300_000 })
  expect(dialog().get('progress').attributes('value')).toBe('50')
  expect(dialog().text()).toContain('5.3 of 10.6 MB downloaded')
  await press('cancel-update')
  await change({ phase: 'installing' })
  expect(dialog().get('.step').find('button').exists()).toBe(false)
  await change({ phase: 'installed', activeSessions: 2 })
  expect(dialog().text()).toContain('Restarting ends 2 open sessions.')
  await press('restart-pegasus')
  expect(service.calls).toEqual(['install', 'cancelDownload', 'restart 2'])
})

test('the dialog is not inside the row, so a hidden sidebar does not hide it', async () => {
  const { wrapper, press } = await mountSection(offered)
  await press('open-update')
  expect(wrapper.element.querySelector('dialog')).toBeNull()
  expect(document.body.querySelector('dialog')?.open).toBe(true)
})

test('closing the dialog changes nothing in the backend', async () => {
  const { service, dialog, press } = await mountSection({ ...offered, phase: 'installed' })
  await press('open-update')
  await press('close-update')
  expect(dialog().exists()).toBe(false)
  expect(service.calls).toEqual([])
})

test('looks for a new version when asked', async () => {
  const { service, dialog, press, change } = await mountSection()
  await press('open-update')
  expect(dialog().text()).toContain('has not looked for a new version yet')
  await press('check-update')
  await change({ phase: 'checking' })
  expect(dialog().get('[name=check-update]').attributes('disabled')).toBeDefined()
  await change({ phase: 'idle', checked: true })
  expect(dialog().text()).toContain('There is no newer version.')
  expect(service.calls).toEqual(['check'])
})

test('shows why a step failed, the lines of apt included', async () => {
  const { dialog, press, change } = await mountSection(offered)
  await press('open-update')
  await change({
    failure: { code: 'update.apt_failed', detail: 'x', params: { output: 'E: a\nE: b' } },
  })
  expect(dialog().get('[role=alert]').element.textContent).toContain('E: a\nE: b')
  await change({ failure: null })
  expect(dialog().find('[role=alert]').exists()).toBe(false)
})

test('asks again when a restart would end more sessions', async () => {
  const { service, dialog, press } = await mountSection({ ...offered, phase: 'installed' })
  await press('open-update')
  const cause = { code: 'update.more_sessions', detail: 'x', params: { count: '1' } }
  service.failures.restart = new Error('refused', { cause })
  service.current = { ...service.current, activeSessions: 1 }
  await press('restart-pegasus')
  expect(dialog().get('[role=alert]').text()).toContain('Restarting now ends 1.')
  expect(dialog().get('[data-field=sessions]').text()).toBe('Restarting ends 1 open session.')
})

test('without pkexec it shows the command in place of the button', async () => {
  const { dialog, press } = await mountSection({ ...offered, manualCommand: 'curl x && y' })
  await press('open-update')
  expect(dialog().get('code').text()).toBe('curl x && y')
  expect(dialog().find('[name=install-update]').exists()).toBe(false)
})

test('the switch shows what is saved', async () => {
  const { service, dialog, press } = await mountSection()
  await press('open-update')
  const box = dialog().get<HTMLInputElement>('[name=automatic-update-checks]')
  expect(box.element.checked).toBe(true)
  service.failures.setAutomatic = new Error('disk full')
  await box.setValue(false)
  await flushPromises()
  expect(box.element.checked).toBe(true)
  expect(dialog().find('[role=alert]').exists()).toBe(true)
  service.failures = {}
  await box.setValue(false)
  await flushPromises()
  expect(box.element.checked).toBe(false)
  expect(service.calls).toEqual(['setAutomatic false', 'setAutomatic false'])
})
