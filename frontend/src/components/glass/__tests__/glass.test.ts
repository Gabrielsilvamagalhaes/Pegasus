import { enableAutoUnmount, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { nextTick, ref } from 'vue'
import { FakeGlassPainters } from '../../../services/glass/__tests__/FakeGlassPainter'
import { createGlassPainterKey } from '../../../services/glass/glassPainter'
import { isGlassShownKey } from '../../../services/glass/isGlassShown'
import GlassGround from '../GlassGround.vue'
import GlassPlate from '../GlassPlate.vue'

const root = document.documentElement

beforeEach(() => setActivePinia(createPinia()))
enableAutoUnmount(afterEach)

test('a floating part has glass only in a theme of glass', async () => {
  const isGlass = ref(false)
  const wrapper = mount(GlassPlate, {
    global: { provide: { [isGlassShownKey as symbol]: isGlass } },
  })
  expect(wrapper.find('canvas').exists()).toBe(false)
  isGlass.value = true
  await nextTick()
  expect(wrapper.find('.glass-frost').exists()).toBe(true)
  expect(wrapper.find('canvas.glass-plate').exists()).toBe(true)
})

test('a part that stands alone has no glass', () => {
  expect(mount(GlassPlate).find('canvas').exists()).toBe(false)
})

test('the ground says that it draws, and takes it back', () => {
  const painters = new FakeGlassPainters()
  const provide = { [createGlassPainterKey as symbol]: painters.create }
  const wrapper = mount(GlassGround, { global: { provide } })
  expect(root.dataset.glassDrawn).toBe('true')
  wrapper.unmount()
  expect(root.dataset.glassDrawn).toBeUndefined()
  expect(painters.made.every(({ isDisposed }) => isDisposed)).toBe(true)
})

test('without a graphics card the styles draw', () => {
  mount(GlassGround)
  expect(root.dataset.glassDrawn).toBe('false')
})
