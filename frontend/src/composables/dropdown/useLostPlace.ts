import { onBeforeUnmount, onMounted } from 'vue'

/**
 * Calls `lose` when `anchor` moves away from under what is placed by it: the window
 * changed its size, or something around the anchor scrolled.
 *
 * @example useLostPlace(button, () => emit('close'))
 */
export function useLostPlace(anchor: HTMLElement, lose: () => void): void {
  const { left, top } = anchor.getBoundingClientRect()

  function onScroll(): void {
    // Not any scroll: a terminal does it while it prints. And the focus can scroll the
    // anchor into view just before, which is told of only after the list is open.
    const now = anchor.getBoundingClientRect()
    if (now.left !== left || now.top !== top) lose()
  }
  onMounted(() => {
    window.addEventListener('resize', lose)
    window.addEventListener('scroll', onScroll, true)
  })
  onBeforeUnmount(() => {
    window.removeEventListener('resize', lose)
    window.removeEventListener('scroll', onScroll, true)
  })
}
