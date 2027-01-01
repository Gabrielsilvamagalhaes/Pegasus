import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import {
  FakeUpdateService,
  updateState,
} from '../../../services/update/__tests__/FakeUpdateService'
import { updateServiceKey } from '../../../services/update/updateService'
import { FakeLinkOpener } from '../../../services/window/__tests__/FakeLinkOpener'
import { linkOpenerKey } from '../../../services/window/linkOpener'
import { useSettingsStore } from '../../../stores/settings/useSettingsStore'
import type { UpdateState } from '../../../types/update/update'
import cornerSource from '../../window/cornerToast.css?raw'
import UpdateDialog from '../UpdateDialog.vue'
import UpdateSection from '../UpdateSection.vue'
import UpdateToast from '../UpdateToast.vue'

let unmount = () => {}
beforeEach(() => setActivePinia(createPinia()))
afterEach(() => unmount())

async function mountSection(changes: Partial<UpdateState> = {}) {
  const service = new FakeUpdateService(updateState(changes))
  const links = new FakeLinkOpener()
  const clipboard = new FakeTerminalClipboard()
  const wrapper = mount(UpdateSection, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: {
        [updateServiceKey as symbol]: service,
        [linkOpenerKey as symbol]: links,
        [terminalClipboardKey as symbol]: clipboard,
      },
    },
  })
  unmount = () => wrapper.unmount()
  await flushPromises()
  // Both are teleported to the body: a wrapper finds them only as components.
  const toast = () => wrapper.findComponent(UpdateToast)
  const dialog = () => wrapper.findComponent(UpdateDialog)
  const press = async (name: string) => {
    await (dialog().exists() ? dialog() : name.startsWith('toast-') ? toast() : wrapper)
      .get(`[name=${name}]`)
      .trigger('click')
    await flushPromises()
  }
  const change = async (changed: Partial<UpdateState>) => {
    service.become(changed)
    await flushPromises()
  }
  return { service, links, clipboard, wrapper, dialog, toast, press, change }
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
  expect(dialog().text()).toContain('10.6 MB from GitHub')
  await press('install-update')
  await change({ phase: 'downloading', receivedBytes: 5_300_000 })
  expect(dialog().get('progress').attributes('value')).toBe('50')
  expect(dialog().text()).toContain('5.3 of 10.6 MB downloaded')
  await press('cancel-update')
  await change({ phase: 'installing' })
  expect(dialog().find('.step .primary').exists()).toBe(false)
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

test('with nothing new the row leads to the preferences', async () => {
  const { dialog, press } = await mountSection({ checked: true })
  await press('open-update')
  expect(dialog().exists()).toBe(false)
  expect(useSettingsStore()).toMatchObject({ isOpen: true, tab: 'preferences' })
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
  const { dialog, press, clipboard } = await mountSection({
    ...offered,
    manualCommand: 'curl x && y',
  })
  await press('open-update')
  expect(dialog().get('code').text()).toBe('curl x && y')
  expect(dialog().find('[name=install-update]').exists()).toBe(false)
  await press('copy-update-command')
  expect(clipboard.text).toBe('curl x && y')
})

test('the toast goes from the offer to the restart', async () => {
  const { service, toast, press, change } = await mountSection()
  expect(toast().find('section').exists()).toBe(false)
  await change(offered)
  expect(toast().get('[role=status]').text()).toBe('Pegasus 0.2.0 is available')
  await press('toast-install')
  await change({ phase: 'downloading', receivedBytes: 5_300_000 })
  expect(toast().get('progress').attributes('value')).toBe('50')
  await press('toast-cancel')
  await change({ phase: 'installing' })
  expect(toast().find('button').exists()).toBe(false)
  await change({ phase: 'installed', activeSessions: 1 })
  expect(toast().text()).toContain('Restarting ends 1 open session.')
  await press('toast-restart')
  expect(service.calls).toEqual(['install', 'cancelDownload', 'restart 1'])
})

test('Later puts the toast off, and the row brings it back', async () => {
  const { toast, dialog, press, change } = await mountSection(offered)
  await press('toast-later')
  await change({ checked: true })
  expect(toast().find('section').exists()).toBe(false)
  await press('open-update')
  expect(toast().find('section').exists()).toBe(true)
  expect(dialog().exists()).toBe(false)
})

test('the toast says why it failed and tries again', async () => {
  const { service, toast, press, change } = await mountSection(offered)
  await change({ failure: { code: 'update.apt_failed', detail: 'x', params: { output: 'E: a' } } })
  expect(toast().get('section').attributes('data-kind')).toBe('failed')
  expect(toast().text()).toContain('E: a')
  await press('toast-retry')
  expect(service.calls).toEqual(['install'])
})

test('the toast leads to the command where Pegasus cannot install, and gives way to it', async () => {
  const { toast, dialog, press } = await mountSection({ ...offered, manualCommand: 'curl x' })
  await press('toast-command')
  expect(dialog().get('code').text()).toBe('curl x')
  expect(toast().find('section').exists()).toBe(false)
})

// It is in the body, after a window as high as the page: any other place made the page 1px
// higher, and a scroll bar showed along the whole window in 0.7.0.
test('what a screen reader hears of an update takes no room under the window', () => {
  expect(cornerSource).toMatch(/\.said \{\s*position: fixed;\s*top: 0;/)
})

// In the body, it was drawn over the logo of the opening after an update.
test('the toast waits for the window to open', () => {
  expect(cornerSource).toMatch(/\[data-opening\] \.corner-toast \{\s*display: none;/)
})
