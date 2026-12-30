import { flushPromises, mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import CloseWindowDialog from '../CloseWindowDialog.vue'
import { terminalFakes } from './mountWorkspace'

function mountDialog() {
  const { closing, provide } = terminalFakes()
  const global = { plugins: [createTranslations()], provide }
  const wrapper = mount(CloseWindowDialog, { global, attachTo: document.body })
  const dialog = () => wrapper.get<HTMLDialogElement>('dialog').element
  return { closing, wrapper, dialog }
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
