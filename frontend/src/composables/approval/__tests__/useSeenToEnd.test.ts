import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent, h, useTemplateRef } from 'vue'
import { useSeenToEnd } from '../useSeenToEnd'
import { FakeResizeObserver } from './FakeResizeObserver'

const box = { shown: 100, content: 300 }

beforeEach(() => {
  FakeResizeObserver.live.clear()
  Object.assign(box, { shown: 100, content: 300 })
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockImplementation(() => box.shown)
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => box.content)
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

/** `shown` is whether the user can see the box, `text` what it holds. */
function mountBox(shown = true) {
  const props = { shown: Boolean, text: String }
  const Box = defineComponent({
    props,
    setup(given) {
      const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'), () => given.shown)
      return () => h('div', { ref: 'box', title: given.text }, String(seen.value))
    },
  })
  return mount(Box, { props: { shown, text: 'ls' } })
}

/** Gives the box another height and says so, as a browser does. */
async function resize(wrapper: ReturnType<typeof mountBox>, shown: number): Promise<void> {
  box.shown = shown
  FakeResizeObserver.resize()
  await wrapper.vm.$nextTick()
}

test('a text that fits was seen at once, and one that does not was not', async () => {
  const long = mountBox()
  await long.vm.$nextTick()
  expect(long.text()).toBe('false')
  box.content = 101
  const short = mountBox()
  await short.vm.$nextTick()
  expect(short.text()).toBe('true')
})

test('what the user saw of another size does not count', async () => {
  const wrapper = mountBox()
  await resize(wrapper, 300)
  expect(wrapper.text()).toBe('true')
  await resize(wrapper, 300)
  expect(wrapper.text()).toBe('true')
  await resize(wrapper, 100)
  expect(wrapper.text()).toBe('false')
  wrapper.unmount()
  expect([...FakeResizeObserver.live]).toHaveLength(0)
})

test('another text has not been seen', async () => {
  box.content = 100
  const wrapper = mountBox()
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toBe('true')
  box.content = 300
  await wrapper.setProps({ text: 'ls; rm x' })
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toBe('false')
})

test('a box nobody can see shows nothing, until it is on screen', async () => {
  box.content = 100
  const wrapper = mountBox(false)
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toBe('false')
  await wrapper.setProps({ shown: true })
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toBe('true')
})

test('a window that is minimized shows nothing either', async () => {
  box.content = 100
  const visibility = vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden')
  const wrapper = mountBox()
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toBe('false')
  visibility.mockReturnValue('visible')
  document.dispatchEvent(new Event('visibilitychange'))
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toBe('true')
})
