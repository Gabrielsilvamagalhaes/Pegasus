import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import WindowDialog from '../WindowDialog.vue'

function mountDialog(open: boolean) {
  return mount(WindowDialog, {
    attachTo: document.body,
    props: { open, title: 'Claude Code' },
    slots: { default: '<p>status</p>' },
    global: { plugins: [createTranslations()] },
  })
}

test('opens and closes as its owner says, and keeps its content', async () => {
  const wrapper = mountDialog(false)
  const { element } = wrapper.get('dialog')
  expect([element.open, wrapper.text()]).toEqual([false, 'Claude Codestatus'])
  await wrapper.setProps({ open: true })
  expect(element.open).toBe(true)
  await wrapper.setProps({ open: false })
  expect(element.open).toBe(false)
  wrapper.unmount()
})

test('its button asks the owner to close it', async () => {
  const wrapper = mountDialog(true)
  await wrapper.get('[name=close-dialog]').trigger('click')
  expect(wrapper.emitted('update:open')?.[0]).toEqual([false])
  wrapper.unmount()
})
