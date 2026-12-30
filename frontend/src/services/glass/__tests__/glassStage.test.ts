import { beforeEach, expect, test } from 'vitest'
import { createGlassStage, type GlassMood } from '../glassStage'
import { FakeGlassPainters } from './FakeGlassPainter'
import { placedElement, placeElement } from './placedElement'

const mood: GlassMood = {
  isLight: false,
  ground: [0.05, 0.08, 0.14],
  pointer: [0, 0, 0],
  ripple: [0, 0, 9],
  time: 3,
  isStill: false,
  isCalm: false,
  tint: 0.35,
  bend: 1,
  waves: [],
  origin: { x: 670, y: 9, width: 118, height: 32 },
  ratio: 1,
}
const place = { x: 495, y: 45, width: 291, height: 225 }
const floating =
  '<div data-glass="over"><div class="glass-frost"></div><canvas class="glass-plate"></canvas></div>'

function openStage() {
  const painters = new FakeGlassPainters()
  const ghost = document.createElement('canvas')
  ghost.hidden = true
  const stage = createGlassStage(
    { ground: document.createElement('canvas'), ghost },
    painters.create,
  )
  if (!stage) throw new Error('no stage; expected one with painters')
  const [under, over] = painters.made
  if (!under || !over) throw new Error('no painters; expected two')
  return { stage, under, over, ghost }
}

beforeEach(() => {
  document.body.innerHTML = ''
})

test('there is none without a graphics card', () => {
  const painters = new FakeGlassPainters()
  painters.hasGraphicsCard = false
  const canvases = {
    ground: document.createElement('canvas'),
    ghost: document.createElement('canvas'),
  }
  expect(createGlassStage(canvases, painters.create)).toBeNull()
})

test('a pane is where its element is, and swings after it', () => {
  const { stage, under } = openStage()
  const side = placedElement('<aside data-glass="side"></aside>', {
    x: 10,
    y: 48,
    width: 256,
    height: 700,
  })
  expect(stage.draw(mood, 0.016)).toBe(false)
  placeElement(side, { x: 10, y: 48, width: 356, height: 700 })
  expect(stage.draw(mood, 0.016)).toBe(true)
  const width = under.painted.at(-1)?.panes[0]?.rect.width ?? 0
  expect(width).toBeGreaterThan(256)
  expect(width).toBeLessThan(356)
  stage.draw({ ...mood, isStill: true }, 0.016)
  expect(under.painted.at(-1)?.panes[0]?.rect.width).toBe(356)
})

test('a menu grows out of what was clicked, on a canvas of its own', () => {
  const { stage, under, over } = openStage()
  const menu = placedElement(floating, place)
  expect(stage.draw(mood, 0.016)).toBe(true)
  expect(under.painted.at(-1)?.panes).toEqual([])
  expect(over.painted.at(-1)?.panes[0]?.rect.width).toBeLessThan(150)
  for (let frame = 0; frame < 120; frame += 1) stage.draw(mood, 0.016)
  expect(over.painted.at(-1)?.panes[0]?.rect).toEqual(place)
  const frost = menu.querySelector<HTMLElement>('.glass-frost')
  expect(frost?.style.clipPath).toBe('inset(0px 0px 0px 0px round 22px)')
})

test('a menu that closes shrinks and fades', () => {
  const { stage, ghost } = openStage()
  const menu = placedElement(floating, place)
  stage.draw(mood, 0.016)
  menu.remove()
  expect(stage.draw(mood, 0.05)).toBe(true)
  expect(ghost.hidden).toBe(false)
  expect(Number(ghost.style.opacity)).toBeCloseTo(0.75)
  stage.draw(mood, 0.05)
  stage.draw(mood, 0.2)
  expect(ghost.hidden).toBe(true)
  expect(stage.draw(mood, 0.016)).toBe(false)
})

test('only what cuts nothing off has a shadow, which would darken the corners of a dialog', () => {
  const { stage, over } = openStage()
  const element = placedElement(floating, place)
  const still = { ...mood, isStill: true }
  stage.draw(still, 0.016)
  expect(over.painted.at(-1)?.frame).toMatchObject({ hasShadow: true, width: place.width + 120 })
  element.style.overflowY = 'clip'
  stage.draw(still, 0.016)
  expect(over.painted.at(-1)?.frame).toMatchObject({ hasShadow: false, width: place.width })
})

test('nothing swings when less motion is wanted', () => {
  const { stage, over, ghost } = openStage()
  const menu = placedElement(floating, place)
  const still = { ...mood, isStill: true }
  expect(stage.draw(still, 0.016)).toBe(false)
  expect(over.painted.at(-1)?.panes[0]?.rect).toEqual(place)
  menu.remove()
  expect(stage.draw(still, 0.016)).toBe(false)
  expect(ghost.hidden).toBe(true)
})

test('lets both painters go', () => {
  const { stage, under, over } = openStage()
  stage.dispose()
  expect([under.isDisposed, over.isDisposed]).toEqual([true, true])
})

test('a menu that fades when the drawing ends does not stay over the window', () => {
  const { stage, ghost } = openStage()
  const menu = placedElement(floating, place)
  stage.draw(mood, 0.016)
  menu.remove()
  stage.draw(mood, 0.05)
  expect(ghost.hidden).toBe(false)
  stage.dispose()
  expect(ghost.hidden).toBe(true)
})
