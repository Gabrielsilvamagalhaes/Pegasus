import type { GlassPane, GlassPaneKind, GlassRect } from '../../types/glass/glassPane'

/** An element that stands on a pane of glass. */
export interface PaneElement extends GlassPane {
  element: HTMLElement
}

function rectOf(element: Element): GlassRect {
  const { x, y, width, height } = element.getBoundingClientRect()
  return { x, y, width, height }
}

/** From the top of the first to the bottom of the second. */
function joined(first: GlassRect, second: GlassRect): GlassRect {
  return { ...first, height: second.y + second.height - first.y }
}

function isShown(element: HTMLElement, { width, height }: GlassRect): boolean {
  if (width < 3 || height < 3) return false
  // Over a modal dialog the drawing is behind its backdrop: see AboveModal.vue.
  if (element.closest('.over-modal')) return false
  return getComputedStyle(element).visibility !== 'hidden'
}

/** `data-glass-join`: the pane goes on under the next element, such as the bar of a terminal. */
function paneOf(element: HTMLElement): PaneElement {
  const next = 'glassJoin' in element.dataset ? element.nextElementSibling : null
  const own = rectOf(element)
  return {
    element,
    rect: next ? joined(own, rectOf(next)) : own,
    kind: element.dataset.glass as GlassPaneKind,
    isDanger: element.dataset.glassTone === 'danger',
  }
}

/** An open file and the terminal under it are panes of their own in that of the workspace. */
function isSplit(outer: PaneElement, all: readonly PaneElement[]): boolean {
  if (outer.kind !== 'content') return false
  return all.some(
    ({ element, kind }) =>
      kind === 'content' && element !== outer.element && outer.element.contains(element),
  )
}

/**
 * The panes that show in `root`: what has `data-glass`. A pane of content around others
 * gives way to them.
 *
 * @example const panes = shownPanes(document)
 */
export function shownPanes(root: ParentNode): PaneElement[] {
  const all = [...root.querySelectorAll<HTMLElement>('[data-glass]')].map(paneOf)
  const shown = all.filter(({ element, rect }) => isShown(element, rect))
  return shown.filter((pane) => !isSplit(pane, shown))
}
