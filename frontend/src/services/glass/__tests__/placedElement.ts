import type { GlassRect } from '../../../types/glass/glassPane'

/** Adds an element that says it is at `rect`: happy-dom lays nothing out. */
export function placedElement(
  html: string,
  { x, y, width, height }: GlassRect,
  parent: Element = document.body,
): HTMLElement {
  const holder = document.createElement('div')
  holder.innerHTML = html
  const element = holder.firstElementChild as HTMLElement
  placeElement(element, { x, y, width, height })
  parent.append(element)
  return element
}

/** Moves it. `scale` is how large an animation shows it, and `rect` is what it shows. */
export function placeElement(
  element: HTMLElement,
  { x, y, width, height }: GlassRect,
  scale = 1,
): void {
  element.getBoundingClientRect = () => new DOMRect(x, y, width, height)
  Object.defineProperty(element, 'offsetWidth', { configurable: true, value: width / scale })
}
