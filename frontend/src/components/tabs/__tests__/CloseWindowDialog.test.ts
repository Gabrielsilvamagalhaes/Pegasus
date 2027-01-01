import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { useLastTabsStore } from '../../../stores/lasttabs/useLastTabsStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import CloseWindowDialog from '../CloseWindowDialog.vue'
import { terminalFakes } from './mountWorkspace'

beforeEach(() => setActivePinia(createPinia()))

function mountDialog() {
  const { closing, terminal, provide } = terminalFakes()
  const global = { plugins: [createTranslations()], provide }
  const wrapper = mount(CloseWindowDialog, { global, attachTo: document.body })
  const dialog = () => wrapper.get<HTMLDialogElement>('dialog').element
  return { closing, terminal, wrapper, dialog }
}

test('asks before closing over active sessions, and can be refused', async () => {
  const { closing, wrapper, dialog } = mountDialog()
  expect(dialog().open).toBe(false)
  closing.requestClose(2)
  await flushPromises()
  expect(dialog().open).toBe(true)
  expect(wrapper.text()).toContain('2 sessions are still active.')
  await wrapper.get('[name=keep-window]').trigger('click')
  expect(dialog().open).toBe(false)
  expect(closing.confirmed).toBe(0)
})

test('closes the window once confirmed', async () => {
  const { closing, wrapper } = mountDialog()
  closing.requestClose(1)
  await flushPromises()
  expect(wrapper.text()).toContain('1 session is still active.')
  await wrapper.get('[name=confirm-window-close]').trigger('click')
  expect(closing.confirmed).toBe(1)
})

test('says how many files would lose their text, also without a session', async () => {
  const { closing, wrapper } = mountDialog()
  await closing.noteUnsavedFiles(2)
  closing.requestClose(0)
  await flushPromises()
  expect(wrapper.text()).toContain('2 files are not saved.')
  expect(wrapper.text()).not.toContain('still active')
})

test('says how many changes of a database would be lost', async () => {
  const { closing, wrapper } = mountDialog()
  await closing.noteUnappliedChanges(1)
  closing.requestClose(0)
  await flushPromises()
  expect(wrapper.text()).toContain('1 change of a database is not applied.')
})

test('says that the tabs come back, when they do', async () => {
  const { closing, terminal, wrapper } = mountDialog()
  closing.requestClose(1)
  const tabs = useTabStore()
  tabs.adopt(terminal, liveSession('agents', { opener: 'agent' }))
  await flushPromises()
  expect(wrapper.text()).not.toContain('come back')
  tabs.adopt(terminal, liveSession('users'))
  await flushPromises()
  expect(wrapper.text()).toContain('Your tabs come back the next time you open Pegasus.')
  useLastTabsStore().isOn = false
  await flushPromises()
  expect(wrapper.text()).not.toContain('come back')
})
