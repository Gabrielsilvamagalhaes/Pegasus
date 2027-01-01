import { mount } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { defineComponent, h, shallowRef } from 'vue'
import { usePopoverDismissal } from '../usePopoverDismissal'

afterEach(() => {
  document.body.innerHTML = ''
})

test('a press outside closes, one inside does not, and none once it is gone', () => {
  document.body.innerHTML = '<div id="root"><button></button></div><p></p>'
  const root = shallowRef(document.querySelector<HTMLElement>('#root'))
  let closed = 0
  const popover = defineComponent(() => {
    usePopoverDismissal(root, () => closed++)
    return () => h('i')
  })
  const press = (selector: string) =>
    document
      .querySelector(selector)
      ?.dispatchEvent(new window.Event('pointerdown', { bubbles: true }))
  const wrapper = mount(popover)
  press('button')
  expect(closed).toBe(0)
  press('p')
  expect(closed).toBe(1)
  wrapper.unmount()
  press('p')
  expect(closed).toBe(1)
})
