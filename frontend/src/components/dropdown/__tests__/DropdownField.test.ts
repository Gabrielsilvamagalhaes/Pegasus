import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import DropdownField from '../DropdownField.vue'

enableAutoUnmount(afterEach)

const options = ['backup', 'web-1', 'web-2'].map((text) => ({ value: text, text }))

function show(value = 'web-1', offered = options) {
  const wrapper = mount(DropdownField<string>, {
    attachTo: document.body,
    props: { name: 'host', label: 'Host', value, options: offered, placeholder: 'Choose a host' },
  })
  const field = wrapper.get('[name=host]')
  const list = () => document.querySelector('[role=listbox]')
  /** The option that the field names to a screen reader. */
  const current = () =>
    document.getElementById(field.attributes('aria-activedescendant') ?? '')?.textContent?.trim()
  const press = (key: string, more: KeyboardEventInit = {}) =>
    field.trigger('keydown', { key, ...more })
  const chosen = () => wrapper.emitted('choose')?.flat() ?? []
  return { wrapper, field, list, current, press, chosen }
}

test('shows the chosen option, or the placeholder', async () => {
  const { wrapper, field } = show()
  expect(field.text()).toBe('web-1')
  await wrapper.setProps({ value: '' })
  expect(field.text()).toBe('Choose a host')
})

test('a click opens the list at the chosen option, and another closes it', async () => {
  const { field, list, current } = show()
  await field.trigger('click')
  expect(current()).toBe('web-1')
  expect(list()?.querySelector('[aria-selected=true]')?.textContent?.trim()).toBe('web-1')
  await field.trigger('click')
  expect(list()).toBeNull()
})

test('a click on an option asks for it and closes the list', async () => {
  const { wrapper, field, list, chosen } = show()
  await field.trigger('click')
  list()?.querySelector<HTMLElement>('[data-value=web-2]')?.click()
  await wrapper.vm.$nextTick()
  expect(chosen()).toEqual(['web-2'])
  expect(list()).toBeNull()
  // What is shown is up to the parent.
  expect(field.text()).toBe('web-1')
})

test('the keys move, choose and give up', async () => {
  const { list, current, press, chosen } = show()
  await press('ArrowDown')
  expect(current()).toBe('web-1')
  await press('ArrowDown')
  await press('ArrowDown')
  expect(current()).toBe('web-2')
  await press('Home')
  expect(current()).toBe('backup')
  await press('Escape')
  expect([list(), chosen()]).toEqual([null, []])
  await press('w')
  expect(current()).toBe('web-2')
  await press('Enter', { repeat: true })
  expect(list()).not.toBeNull()
  await press('Enter')
  expect([list(), chosen()]).toEqual([null, ['web-2']])
})

test('Escape in the open list does not reach what is around it', async () => {
  const { press } = show()
  const heard: string[] = []
  const listener = (event: KeyboardEvent) => heard.push(event.key)
  document.body.addEventListener('keydown', listener)
  await press('ArrowDown')
  await press('Escape')
  await press('Escape')
  document.body.removeEventListener('keydown', listener)
  expect(heard).toEqual(['Escape'])
})

test('closes when the focus goes, on a shortcut and with another window size', async () => {
  const { wrapper, field, list, press } = show()
  const reasons = [
    () => field.trigger('blur'),
    () => press('k', { ctrlKey: true }),
    () => window.dispatchEvent(new Event('resize')),
  ]
  for (const leave of reasons) {
    await field.trigger('click')
    expect(list()).not.toBeNull()
    await leave()
    await wrapper.vm.$nextTick()
    expect(list()).toBeNull()
  }
})

test('closes when a scroll moves the field, and not when it stays where it is', async () => {
  const { wrapper, field, list } = show()
  const place = vi.spyOn(field.element, 'getBoundingClientRect')
  const scrollTo = async (top: number) => {
    place.mockReturnValue(new DOMRect(0, top, 100, 36))
    document.body.dispatchEvent(new Event('scroll'))
    await wrapper.vm.$nextTick()
  }
  place.mockReturnValue(new DOMRect(0, 200, 100, 36))
  await field.trigger('click')
  // The focus scrolled the field into view just before, or a terminal scrolls.
  await scrollTo(200)
  expect(list()).not.toBeNull()
  await scrollTo(180)
  expect(list()).toBeNull()
})

test('has nothing to open without options', async () => {
  const { field, list } = show('', [])
  await field.trigger('click')
  expect(list()).toBeNull()
})
