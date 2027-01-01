/**
 * Moves the thumb of each `[data-glass-thumb]` under what is chosen in it. The thumb is
 * drawn by styles/glass.css between two edges, and the one in front goes first.
 *
 * @example placeThumbs(document)
 */
export function placeThumbs(root: ParentNode): void {
  for (const group of root.querySelectorAll<HTMLElement>('[data-glass-thumb]')) {
    const chosen = group.querySelector<HTMLElement>('[aria-pressed="true"], [aria-selected="true"]')
    group.toggleAttribute('data-glass-chosen', chosen !== null)
    if (chosen) placeThumb(group, chosen)
  }
}

function placeThumb(group: HTMLElement, chosen: HTMLElement): void {
  const outer = group.getBoundingClientRect()
  const inner = (chosen.closest<HTMLElement>('[data-glass-tab]') ?? chosen).getBoundingClientRect()
  // What opens grows to its size (glass-arrives in styles/glassMotion.css), and nothing
  // measures again once it has: the edges are those of the full size.
  const scale = outer.width / group.offsetWidth || 1
  const left = Math.round((inner.left - outer.left) / scale + group.scrollLeft)
  const right = Math.round((outer.width - inner.width) / scale - left)
  const before = Number.parseFloat(group.style.getPropertyValue('--thumb-left'))
  if (before !== left) group.dataset.glassGo = left > before ? 'right' : 'left'
  group.style.setProperty('--thumb-left', `${left}px`)
  group.style.setProperty('--thumb-right', `${right}px`)
}

/**
 * Lights the row under the pointer, in the `[data-glass-rows]` it is in: its value is the
 * selector of a row. The light runs from row to row, and goes out in all other lists.
 *
 * @example lightRow(document, event.target)
 */
export function lightRow(root: ParentNode, target: Element | null): void {
  const list = target?.closest<HTMLElement>('[data-glass-rows]') ?? null
  const row = list ? target?.closest<HTMLElement>(list.dataset.glassRows ?? '') : null
  for (const other of root.querySelectorAll<HTMLElement>('[data-glass-lit]')) {
    if (other !== list || !row) other.removeAttribute('data-glass-lit')
  }
  if (!list || !row) return
  const place = row.getBoundingClientRect()
  const top = `${place.top - list.getBoundingClientRect().top + list.scrollTop}px`
  if (list.dataset.glassLit !== undefined && top === list.style.getPropertyValue('--row-top'))
    return
  list.style.setProperty('--row-top', top)
  list.style.setProperty('--row-height', `${place.height}px`)
  // From nowhere it lights up in place.
  list.dataset.glassLit = list.dataset.glassLit === undefined ? 'still' : 'moving'
}
