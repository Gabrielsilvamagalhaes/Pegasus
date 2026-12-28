import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import type { PickerOption } from '../../../types/picker/pickerOption'
import OptionPicker from '../OptionPicker.vue'

const options: PickerOption[] = [
  { key: 'a', title: 'db-1', detail: 'root@10.0.0.1:22', notes: ['prod', ''] },
  { key: 'b', title: 'web-1' },
]

function mountPicker(shown: PickerOption[], empty = '') {
  return mount(OptionPicker, {
    props: {
      name: 'server',
      label: 'Find',
      options: shown,
      empty,
      hint: 'to connect',
      modelValue: '',
    },
    global: { plugins: [createTranslations()] },
  })
}

test('the field names the option that Enter picks', async () => {
  const wrapper = mountPicker(options)
  const field = wrapper.get('[name=server]')
  await field.trigger('keydown', { key: 'ArrowDown' })
  const current = wrapper.get('[aria-selected=true]')
  expect(current.text()).toContain('web-1')
  expect(field.attributes('aria-activedescendant')).toBe(current.attributes('id'))
  await field.trigger('keydown', { key: 'Enter' })
  expect(wrapper.emitted('pick')).toEqual([[options[1]]])
})

test('a click picks the option under it', async () => {
  const wrapper = mountPicker(options)
  await wrapper.get('[data-option=a]').trigger('click')
  expect(wrapper.emitted('pick')).toEqual([[options[0]]])
})

test('without options it says why, and Enter submits what was typed', async () => {
  const wrapper = mountPicker([], 'Nothing has this name.')
  expect(wrapper.text()).toContain('Nothing has this name.')
  await wrapper.get('[name=server]').setValue('x')
  await wrapper.get('[name=server]').trigger('keydown', { key: 'Enter' })
  expect(wrapper.emitted('update:modelValue')).toEqual([['x']])
  expect(wrapper.emitted('submit')).toHaveLength(1)
})
