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

/** Moves it. */
export function placeElement(element: Element, { x, y, width, height }: GlassRect): void {
  element.getBoundingClientRect = () => new DOMRect(x, y, width, height)
}
