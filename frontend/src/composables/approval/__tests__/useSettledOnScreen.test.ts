import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent } from 'vue'
import { useSettledOnScreen } from '../useSettledOnScreen'

enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

function mountThing(shown = true) {
  const thing = defineComponent({
    props: { shown: Boolean },
    setup(props) {
      const settled = useSettledOnScreen(() => props.shown)
      return () => String(settled.value)
    },
  })
  return mount(thing, { props: { shown } })
}

async function pass(milliseconds: number): Promise<void> {
  await vi.advanceTimersByTimeAsync(milliseconds)
}

test('settles a moment after it is on screen', async () => {
  const wrapper = mountThing()
  await pass(699)
  expect(wrapper.text()).toBe('false')
  await pass(1)
  expect(wrapper.text()).toBe('true')
})

test('a window that is hidden settles nothing', async () => {
  const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('visible')
  const wrapper = mountThing()
  await pass(700)
  visibility.mockReturnValue('hidden')
  document.dispatchEvent(new Event('visibilitychange'))
  await pass(5000)
  expect(wrapper.text()).toBe('false')
  visibility.mockReturnValue('visible')
  document.dispatchEvent(new Event('visibilitychange'))
  await pass(700)
  expect(wrapper.text()).toBe('true')
})

test('starts over each time it comes on screen', async () => {
  const wrapper = mountThing(false)
  await pass(5000)
  expect(wrapper.text()).toBe('false')
  await wrapper.setProps({ shown: true })
  await pass(700)
  expect(wrapper.text()).toBe('true')
  await wrapper.setProps({ shown: false })
  expect(wrapper.text()).toBe('false')
  await wrapper.setProps({ shown: true })
  expect(wrapper.text()).toBe('false')
})

// The click that brings the window to the front reaches the page too.
test('starts over when the window gets the focus', async () => {
  const focus = vi.spyOn(document, 'hasFocus').mockReturnValue(false)
  const wrapper = mountThing()
  await pass(5000)
  expect(wrapper.text()).toBe('false')
  focus.mockReturnValue(true)
  window.dispatchEvent(new Event('focus'))
  await pass(600)
  expect(wrapper.text()).toBe('false')
  await pass(100)
  expect(wrapper.text()).toBe('true')
  focus.mockReturnValue(false)
  window.dispatchEvent(new Event('blur'))
  await pass(0)
  expect(wrapper.text()).toBe('false')
})

test('leaves neither a timer nor a listener behind', () => {
  mountThing().unmount()
  window.dispatchEvent(new Event('focus'))
  expect(vi.getTimerCount()).toBe(0)
})
