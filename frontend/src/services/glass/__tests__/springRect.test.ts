import { expect, test } from 'vitest'
import { springAt, stepSpring } from '../springRect'

const button = { x: 700, y: 9, width: 113, height: 32 }
const menu = { x: 495, y: 45, width: 291, height: 225 }

test('swings past its goal and comes to rest there', () => {
  const spring = springAt(button)
  const widths: number[] = []
  let frames = 0
  while (stepSpring(spring, menu, 1 / 60) && frames < 600) {
    widths.push(spring.now.width)
    frames += 1
  }
  expect(Math.max(...widths)).toBeGreaterThan(menu.width)
  expect(spring.now).toEqual(menu)
  expect(frames).toBeLessThan(120)
})

test('a calm one never swings past it', () => {
  const spring = springAt(button)
  const widths: number[] = []
  while (stepSpring(spring, menu, 1 / 60, true)) widths.push(spring.now.width)
  expect(Math.max(...widths)).toBeLessThan(menu.width + 0.1)
  expect(spring.now).toEqual(menu)
})

test('a long step does not throw it away', () => {
  const spring = springAt(button)
  stepSpring(spring, menu, 0.5)
  expect(spring.now.width).toBeGreaterThan(menu.width * 0.8)
  expect(spring.now.width).toBeLessThan(menu.width * 1.2)
})

test('rests when it is where it belongs', () => {
  expect(stepSpring(springAt(menu), menu, 1 / 60)).toBe(false)
})
