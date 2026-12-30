import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { defineComponent, h, shallowRef, useTemplateRef } from 'vue'
import { FakeFrameClock } from '../../../services/glass/__tests__/FakeFrameClock'
import { FakeGlassPainters } from '../../../services/glass/__tests__/FakeGlassPainter'
import { placedElement, placeElement } from '../../../services/glass/__tests__/placedElement'
import { builtInThemes, glassThemeIds } from '../../../services/themes/builtInThemes'
import type { Theme } from '../../../types/themes/theme'
import { useLiquidGlass } from '../useLiquidGlass'

const themeOf = (id: string) => builtInThemes.find((theme) => theme.id === id) as Theme

beforeEach(() => {
  document.body.innerHTML = ''
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
  vi.spyOn(console, 'info').mockImplementation(() => {})
})
afterEach(() => vi.restoreAllMocks())
enableAutoUnmount(afterEach)

function mountGlass() {
  const clock = new FakeFrameClock()
  const painters = new FakeGlassPainters()
  const theme = shallowRef(themeOf(glassThemeIds.dark))
  const root = document.createElement('div')
  const Glass = defineComponent(() => {
    const [ground, ghost] = [
      useTemplateRef<HTMLCanvasElement>('ground'),
      useTemplateRef<HTMLCanvasElement>('ghost'),
    ]
    useLiquidGlass({
      ground,
      ghost,
      theme: () => theme.value,
      createPainter: painters.create,
      clock,
      root,
    })
    return () => h('div', [h('canvas', { ref: 'ground' }), h('canvas', { ref: 'ghost' })])
  })
  const wrapper = mount(Glass, { attachTo: document.body })
  const last = () => painters.made[0]?.painted.at(-1)?.scene
  return { clock, painters, theme, root, wrapper, last }
}

test('the wallpaper drifts while the window has the focus', () => {
  const { clock, last } = mountGlass()
  clock.run(100)
  const before = last()?.time ?? 0
  expect(before).toBeGreaterThan(3)
  vi.mocked(document.hasFocus).mockReturnValue(false)
  clock.run(100)
  expect(clock.isAwaited).toBe(false)
  window.dispatchEvent(new Event('focus'))
  vi.mocked(document.hasFocus).mockReturnValue(true)
  clock.run(10)
  expect(last()?.time).toBeGreaterThan(before)
})

test('follows the theme', async () => {
  const { clock, theme, last } = mountGlass()
  clock.run(2)
  expect(last()?.isLight).toBe(false)
  theme.value = themeOf(glassThemeIds.light)
  await Promise.resolve()
  clock.run(5)
  expect(last()?.isLight).toBe(true)
})

test('the light follows the pointer, and a click makes a wave', () => {
  const { clock, last } = mountGlass()
  window.dispatchEvent(new PointerEvent('pointermove', { clientX: 400, clientY: 300 }))
  window.dispatchEvent(new PointerEvent('pointerdown', { clientX: 400, clientY: 300 }))
  clock.run(60)
  const [x = 0, y = 0, strength = 0] = last()?.pointer ?? []
  expect(x).toBeGreaterThan(390)
  expect(y).toBeGreaterThan(290)
  expect(strength).toBeGreaterThan(0.9)
  expect(last()?.ripple[0]).toBe(400)
})

test('the thumbs find their places before the first drawing', () => {
  const group = placedElement('<div data-glass-thumb><button aria-pressed="true"></button></div>', {
    x: 0,
    y: 0,
    width: 100,
    height: 30,
  })
  const { clock } = mountGlass()
  clock.run(1)
  expect(group.hasAttribute('data-glass-chosen')).toBe(true)
})

test('a slow computer gets less of it, and then the glass of the styles', () => {
  const { clock, painters, root, last } = mountGlass()
  const first = painters.made[0]
  clock.run(30, 80)
  const time = last()?.time
  expect(root.dataset.glassDrawn).toBe('true')
  window.dispatchEvent(new PointerEvent('pointerdown'))
  clock.run(3, 80)
  expect(last()?.time).toBe(time)
  expect(first?.painted.at(-1)?.frame.ratio).toBeLessThan(1)
  for (let click = 0; click < 5; click += 1) {
    window.dispatchEvent(new PointerEvent('pointerdown'))
    clock.run(30, 80)
  }
  expect(root.dataset.glassDrawn).toBe('false')
  expect(first?.isDisposed).toBe(true)
})

test('draws again when the graphics card comes back', () => {
  const { painters, root, wrapper } = mountGlass()
  const ground = wrapper.get('canvas').element
  ground.dispatchEvent(new Event('webglcontextlost', { cancelable: true }))
  expect(root.dataset.glassDrawn).toBe('false')
  ground.dispatchEvent(new Event('webglcontextrestored'))
  expect(root.dataset.glassDrawn).toBe('true')
  expect(painters.made).toHaveLength(4)
})

test('the panes stay with their elements while the window is resized', () => {
  const place = { x: 10, y: 48, width: 256, height: 700 }
  const side = placedElement('<aside data-glass="side"></aside>', place)
  const { clock, painters } = mountGlass()
  const width = () => painters.made[0]?.painted.at(-1)?.panes[0]?.rect.width
  clock.run(3)
  placeElement(side, { ...place, width: 356 })
  window.dispatchEvent(new Event('resize'))
  clock.run(3)
  expect(width()).toBe(356)
})

test('leaves nothing behind', () => {
  const { clock, root, wrapper } = mountGlass()
  clock.run(3)
  wrapper.unmount()
  expect(clock.isAwaited).toBe(false)
  expect(root.dataset.glassDrawn).toBeUndefined()
  window.dispatchEvent(new PointerEvent('pointermove'))
  window.dispatchEvent(new Event('focus'))
  expect(clock.isAwaited).toBe(false)
})
