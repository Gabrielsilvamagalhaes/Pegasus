import type { InjectionKey } from 'vue'

/** The animation that bootOpening.ts began, from when the window is loaded. */
export interface WindowOpening {
  /** Ends when the window is open. */
  play(): Promise<void>
  /** Opens the window at once. */
  end(): void
}

/** What opens the window at once. They reach the window too: nothing typed is lost. */
const impatient = ['keydown', 'pointerdown'] as const

/** Rejections are of animations that `end` took away. */
async function untilStill(element: Element): Promise<void> {
  const moving = element
    .getAnimations({ subtree: true })
    // The prompt blinks on for as long as loading takes.
    .filter(({ effect }) => effect?.getComputedTiming().endTime !== Number.POSITIVE_INFINITY)
  await Promise.allSettled(moving.map(({ finished }) => finished))
}

/** Tells styles/opening.css how far the logo is from its place in the header. */
function aim(logo: Element, goal: Element): void {
  const [from, to] = [logo.getBoundingClientRect(), goal.getBoundingClientRect()]
  const style = (logo as HTMLElement).style
  style.setProperty('--flight-x', `${to.x + to.width / 2 - from.x - from.width / 2}px`)
  style.setProperty('--flight-y', `${to.y + to.height / 2 - from.y - from.height / 2}px`)
  style.setProperty('--flight-scale', String(to.width / from.width))
}

/**
 * Takes over from bootOpening.ts in `page`. Without an opening there it does nothing.
 *
 * @example createWindowOpening(document).play()
 */
export function createWindowOpening(page: Document): WindowOpening {
  const { dataset } = page.documentElement
  const opening = page.querySelector('#opening')

  function end(): void {
    for (const name of impatient) page.removeEventListener(name, end, true)
    delete dataset.opening
    delete dataset.openingLoad
    opening?.remove()
  }

  async function arrive(): Promise<void> {
    const logo = opening?.querySelector('.flight')
    const goal = page.querySelector('[data-opening-goal]')
    if (!logo || !goal || dataset.opening !== 'wing') return
    delete dataset.openingLoad
    aim(logo, goal)
    dataset.opening = 'arriving'
    await untilStill(page.body)
  }

  return {
    end,
    async play() {
      for (const name of impatient) page.addEventListener(name, end, true)
      if (opening && dataset.opening === 'wing') await untilStill(opening)
      await arrive()
      const isCalm = dataset.opening === 'calm'
      end()
      if (isCalm) page.body.animate({ opacity: [0, 1] }, 160)
    },
  }
}

/**
 * Injects the opening. Without one, as in a test, the window is just there.
 *
 * @example const opening = inject(windowOpeningKey, null)
 */
export const windowOpeningKey: InjectionKey<WindowOpening> = Symbol('WindowOpening')
