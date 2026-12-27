import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent, h, useTemplateRef } from 'vue'
import { useSeenToEnd } from '../useSeenToEnd'

/** Tells what it observes when the test changed its size. */
class FakeResizeObserver implements ResizeObserver {
  static readonly live = new Set<FakeResizeObserver>()

  constructor(private readonly listener: () => void) {}

  observe(): void {
    FakeResizeObserver.live.add(this)
  }

  unobserve(): void {}

  disconnect(): void {
    FakeResizeObserver.live.delete(this)
  }

  static resize(): void {
    for (const observer of FakeResizeObserver.live) observer.listener()
  }
}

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

function mountBox() {
  const Box = defineComponent(() => {
    const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'))
    return () => h('div', { ref: 'box' }, String(seen.value))
  })
  return mount(Box)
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

test('a window that grew can show the end, which stays seen', async () => {
  const wrapper = mountBox()
  box.shown = 300
  FakeResizeObserver.resize()
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toBe('true')
  box.shown = 100
  FakeResizeObserver.resize()
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toBe('true')
  wrapper.unmount()
  expect([...FakeResizeObserver.live]).toHaveLength(0)
})
