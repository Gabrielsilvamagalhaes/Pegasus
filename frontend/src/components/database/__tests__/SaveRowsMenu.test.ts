import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { nextTick } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import SaveRowsMenu from '../SaveRowsMenu.vue'

function mountMenu(disabled = false) {
  return mount(SaveRowsMenu, {
    attachTo: document.body,
    props: { name: 'save-rows', text: 'Save as', disabled },
    global: { plugins: [createTranslations()] },
  })
}

describe('SaveRowsMenu', () => {
  it('saves in the format that is chosen, and closes', async () => {
    const wrapper = mountMenu()
    await wrapper.get('[name=save-rows]').trigger('click')
    const texts = wrapper.findAll('[role=menuitem] strong').map((item) => item.text())
    expect(texts).toEqual(['CSV', 'JSON'])

    await wrapper.get('[name=save-rows-json]').trigger('click')

    expect(wrapper.emitted('save')).toEqual([['json']])
    expect(wrapper.find('[role=menu]').exists()).toBe(false)
  })

  it('saves nothing when it is left with Escape', async () => {
    const wrapper = mountMenu()
    wrapper.get<HTMLElement>('[name=save-rows]').element.focus()
    await wrapper.get('[name=save-rows]').trigger('click')

    await wrapper.get('[role=menu]').trigger('keydown', { key: 'Escape' })

    expect(wrapper.find('[role=menu]').exists()).toBe(false)
    expect(wrapper.emitted('save')).toBeUndefined()
    expect(document.activeElement?.getAttribute('name')).toBe('save-rows')
  })

  it('opens over its button at the end of the window', async () => {
    const wrapper = mountMenu()
    const button = wrapper.get('[name=save-rows]').element
    const top = window.innerHeight - 40
    button.getBoundingClientRect = () => new DOMRect(300, top, 100, 32)
    const height = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'offsetHeight')
    Object.defineProperty(HTMLElement.prototype, 'offsetHeight', { configurable: true, value: 100 })

    await wrapper.get('[name=save-rows]').trigger('click')
    await nextTick()

    if (height) Object.defineProperty(HTMLElement.prototype, 'offsetHeight', height)
    expect(wrapper.get<HTMLElement>('[role=menu]').element.style.top).toBe(`${top - 104}px`)
  })

  it('does not open while nothing can be read', async () => {
    const wrapper = mountMenu(true)

    await wrapper.get('[name=save-rows]').trigger('click')

    expect(wrapper.find('[role=menu]').exists()).toBe(false)
  })
})
