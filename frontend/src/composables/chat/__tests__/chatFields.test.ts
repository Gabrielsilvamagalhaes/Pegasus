import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { defineComponent, h, nextTick, ref, shallowRef } from 'vue'
import { useGrowingField } from '../useGrowingField'
import { useStickToEnd } from '../useStickToEnd'

/** happy-dom lays nothing out, so the sizes are given. */
function giveHeights(element: Element, heights: { scrollHeight: number; clientHeight?: number }) {
  for (const [name, value] of Object.entries(heights)) {
    Object.defineProperty(element, name, { configurable: true, value })
  }
}

function mountList() {
  const growth = ref(0)
  let goToEnd = () => {}
  const list = shallowRef<HTMLElement | null>(null)
  const wrapper = mount(
    defineComponent(() => {
      goToEnd = useStickToEnd(list, () => growth.value)
      return () => h('div', { ref: list })
    }),
  )
  const grow = async (scrollHeight: number) => {
    giveHeights(wrapper.element, { scrollHeight, clientHeight: 100 })
    growth.value++
    await nextTick()
  }
  return { element: wrapper.element, grow, goToEnd: () => goToEnd() }
}

describe('useStickToEnd', () => {
  it('follows what is written, unless the user scrolled up', async () => {
    const { element, grow, goToEnd } = mountList()
    await grow(300)
    expect(element.scrollTop).toBe(300)
    element.scrollTop = 40
    element.dispatchEvent(new Event('scroll'))
    await grow(400)
    expect(element.scrollTop).toBe(40)
    goToEnd()
    await grow(500)
    expect(element.scrollTop).toBe(500)
  })

  it('stays at the end when the list gets lower before its own scroll is told', async () => {
    const { element, grow } = mountList()
    await grow(300)
    giveHeights(element, { scrollHeight: 300, clientHeight: 20 })
    element.dispatchEvent(new Event('scroll'))
    await grow(400)
    expect(element.scrollTop).toBe(400)
  })
})

describe('useGrowingField', () => {
  it('makes the field as high as its text', async () => {
    const text = ref('')
    const field = shallowRef<HTMLTextAreaElement | null>(null)
    const wrapper = mount(
      defineComponent(() => {
        useGrowingField(field, () => text.value)
        return () => h('textarea', { ref: field })
      }),
    )
    giveHeights(wrapper.element, { scrollHeight: 84 })
    text.value = 'one\ntwo\nthree'
    await nextTick()
    expect((wrapper.element as HTMLElement).style.height).toBe('84px')
  })
})
