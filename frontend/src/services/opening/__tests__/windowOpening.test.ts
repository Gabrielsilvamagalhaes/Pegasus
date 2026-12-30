import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { createWindowOpening } from '../windowOpening'

/** An animation that ends when it is told to. */
class FakeMovement {
  finish: () => void = () => {}
  readonly finished = new Promise<void>((resolve) => {
    this.finish = resolve
  })

  constructor(private readonly endTime: number) {}

  get effect() {
    return { getComputedTiming: () => ({ endTime: this.endTime }) }
  }
}

const root = document.documentElement
let moving: FakeMovement[]
let fades: number

beforeEach(() => {
  moving = []
  fades = 0
  document.body.innerHTML =
    '<div id="opening"><div class="flight"></div></div><i data-opening-goal></i>'
  Object.assign(Element.prototype, {
    getAnimations: () => moving,
    animate: () => {
      fades += 1
    },
  })
})
afterEach(() => {
  delete root.dataset.opening
  delete root.dataset.openingLoad
})

const isOpen = () => root.dataset.opening === undefined && !document.querySelector('#opening')

test('the logo flies once the wing is open, and then the window is there', async () => {
  root.dataset.opening = 'wing'
  root.dataset.openingLoad = 'slow'
  const [wing, blinking] = [new FakeMovement(900), new FakeMovement(Number.POSITIVE_INFINITY)]
  moving = [wing, blinking]
  const opened = createWindowOpening(document).play()
  expect(root.dataset.opening).toBe('wing')
  const flight = new FakeMovement(600)
  moving = [flight]
  wing.finish()
  await vi.waitFor(() => expect(root.dataset.opening).toBe('arriving'))
  expect(root.dataset.openingLoad).toBeUndefined()
  flight.finish()
  await opened
  expect(isOpen()).toBe(true)
})

test.each(['keydown', 'pointerdown'])('a %s opens the window at once, and reaches it', (name) => {
  root.dataset.opening = 'wing'
  moving = [new FakeMovement(900)]
  void createWindowOpening(document).play()
  let reached = 0
  document.body.addEventListener(name, () => {
    reached += 1
  })
  document.body.dispatchEvent(new Event(name, { bubbles: true }))
  expect(isOpen()).toBe(true)
  expect(reached).toBe(1)
})

test.each([
  ['calm', 1],
  ['off', 0],
])('without the wing nothing flies: %s', async (phase, expected) => {
  root.dataset.opening = phase
  await createWindowOpening(document).play()
  expect(isOpen()).toBe(true)
  expect(fades).toBe(expected)
})
