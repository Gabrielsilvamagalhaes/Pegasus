/** Which row of a terminal the pointer is over. */
export interface FollowedPointer {
  /** Counts from the top of the screen. It is -1 while the pointer is elsewhere. */
  rowAt(cellHeight: number): number
  stop(): void
}

/**
 * Follows the pointer over `screen`, inside `container`. While a button is down, as to
 * select text, the pointer counts as elsewhere.
 *
 * @example const pointer = followPointer(container, screen, redraw)
 */
export function followPointer(
  container: HTMLElement,
  screen: HTMLElement,
  onMove: () => void,
): FollowedPointer {
  let height: number | null = null
  const pointAt = (next: number | null) => {
    height = next
    onMove()
  }
  const onPointerMove = ({ buttons, clientY }: MouseEvent) =>
    pointAt(buttons ? null : clientY - screen.getBoundingClientRect().top)
  const listening = new AbortController()
  const { signal } = listening
  container.addEventListener('mousemove', onPointerMove, { signal })
  container.addEventListener('mouseleave', () => pointAt(null), { signal })
  return {
    rowAt: (cellHeight) => (height === null ? -1 : Math.floor(height / cellHeight)),
    stop: () => listening.abort(),
  }
}
